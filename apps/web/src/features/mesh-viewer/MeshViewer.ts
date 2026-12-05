import type { MeshIssue, Severity } from '@meshinspect/shared-types';
import * as THREE from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';
import { OBJLoader } from 'three/addons/loaders/OBJLoader.js';
import { PLYLoader } from 'three/addons/loaders/PLYLoader.js';
import { STLLoader } from 'three/addons/loaders/STLLoader.js';
import type { MeshFormat } from '../../stores/meshes.ts';

export type ViewMode = 'solid' | 'wireframe' | 'xray' | 'normals';
export type Projection = 'perspective' | 'orthographic';

export interface GeometryInfo {
  vertexCount: number;
  faceCount: number;
  boundingBox: {
    min: [number, number, number];
    max: [number, number, number];
    size: [number, number, number];
  };
}

const BACKGROUND = 0x0c1117;
const MODEL_COLOR = 0x9db8d9;

const SEVERITY_COLORS: Record<Severity, number> = {
  error: 0xf26d6d,
  warning: 0xe8b04d,
  info: 0x6fc2a8,
};

const FOCUS_DURATION_MS = 350;

interface FocusAnim {
  startTarget: THREE.Vector3;
  endTarget: THREE.Vector3;
  startPos: THREE.Vector3;
  endPos: THREE.Vector3;
  startedAt: number;
}

/**
 * Owns the WebGL scene for one inspected mesh.
 *
 * The geometry is centered on load (coordinates are kept in the file's own
 * units; only the centering translation is applied so orbiting feels right).
 * Camera distance, near/far planes and the orthographic frustum are all
 * derived from the bounding sphere, which keeps meshes of any declared unit
 * viewable without rescaling.
 */
export class MeshViewer {
  private renderer: THREE.WebGLRenderer;
  private scene = new THREE.Scene();
  private perspCamera: THREE.PerspectiveCamera;
  private orthoCamera: THREE.OrthographicCamera;
  private controls: OrbitControls;
  private container: HTMLElement;
  private resizeObserver: ResizeObserver;
  private animationId = 0;
  private disposed = false;

  private object: THREE.Object3D | null = null;
  private mesh: THREE.Mesh | null = null;
  private grid: THREE.GridHelper;
  private axes: THREE.AxesHelper;
  private bboxHelper: THREE.Box3Helper | null = null;

  private mode: ViewMode = 'solid';
  private projection: Projection = 'perspective';
  private boundingSphere = new THREE.Sphere();

  private overlays = new Map<string, THREE.Group>();
  private normalsLines: THREE.LineSegments | null = null;
  private focusAnim: FocusAnim | null = null;
  private components: number[][] = [];
  private isolatedComponent: number | null = null;
  private fullGeometry: THREE.BufferGeometry | null = null;

  constructor(container: HTMLElement) {
    this.container = container;
    this.renderer = new THREE.WebGLRenderer({ antialias: true });
    this.renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    this.renderer.setClearColor(BACKGROUND);
    container.appendChild(this.renderer.domElement);

    this.scene.background = new THREE.Color(BACKGROUND);
    this.perspCamera = new THREE.PerspectiveCamera(45, 1, 0.01, 10000);
    this.orthoCamera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.01, 10000);

    const hemi = new THREE.HemisphereLight(0xcfe4ff, 0x22303c, 1.1);
    const key = new THREE.DirectionalLight(0xffffff, 1.6);
    key.position.set(1, 1.4, 1);
    const fill = new THREE.DirectionalLight(0x8899aa, 0.5);
    fill.position.set(-1, -0.6, -1);
    this.scene.add(hemi, key, fill);

    this.grid = new THREE.GridHelper(10, 10, 0x3a4a5c, 0x232e3a);
    this.axes = new THREE.AxesHelper(1);
    this.scene.add(this.grid, this.axes);

    this.controls = new OrbitControls(this.perspCamera, this.renderer.domElement);
    this.controls.enableDamping = true;
    this.controls.dampingFactor = 0.12;

    this.resizeObserver = new ResizeObserver(() => this.resize());
    this.resizeObserver.observe(container);
    this.resize();
    this.animate();
  }

  /** Loads a mesh file buffer and replaces whatever was shown before. */
  load(buffer: ArrayBuffer, format: MeshFormat): GeometryInfo {
    this.clearModel();
    this.clearIssues();
    this.focusAnim = null;
    this.isolatedComponent = null;
    this.fullGeometry = null;
    let parsed: THREE.Object3D;
    if (format === 'stl') {
      const geometry = new STLLoader().parse(buffer);
      parsed = new THREE.Mesh(geometry, this.material());
    } else if (format === 'ply') {
      const geometry = new PLYLoader().parse(buffer);
      geometry.computeVertexNormals();
      parsed = new THREE.Mesh(geometry, this.material());
    } else {
      parsed = new OBJLoader().parse(new TextDecoder().decode(buffer));
    }

    // center on the origin so orbiting feels natural; units are preserved
    const box = new THREE.Box3().setFromObject(parsed);
    const center = box.getCenter(new THREE.Vector3());
    parsed.position.sub(center);

    this.object = parsed;
    this.scene.add(parsed);
    this.mesh = this.findFirstMesh(parsed);
    this.boundingSphere = new THREE.Box3()
      .setFromObject(parsed)
      .getBoundingSphere(new THREE.Sphere());
    this.computeComponents();
    this.buildNormalsLines();

    // scale helpers to the model so the grid stays useful for any unit
    const radius = Math.max(this.boundingSphere.radius, 1e-6);
    this.grid.scale.setScalar((radius * 2.2) / 10);
    this.axes.scale.setScalar(radius * 1.1);

    this.resizeNearFar();
    this.fitCamera();
    this.applyMode();
    return this.info();
  }

  setMode(mode: ViewMode): void {
    this.mode = mode;
    this.applyMode();
  }

  setProjection(projection: Projection): void {
    this.projection = projection;
    const target = this.controls.target.clone();
    if (projection === 'orthographic') {
      this.orthoCamera.position.copy(this.perspCamera.position);
      this.orthoCamera.zoom = 1;
      this.controls.object = this.orthoCamera;
    } else {
      this.perspCamera.position.copy(this.orthoCamera.position);
      this.controls.object = this.perspCamera;
    }
    this.controls.target.copy(target);
    this.resize();
    this.controls.update();
  }

  setShowGrid(show: boolean): void {
    this.grid.visible = show;
  }

  setShowAxes(show: boolean): void {
    this.axes.visible = show;
  }

  setShowBoundingBox(show: boolean): void {
    if (show && !this.bboxHelper && this.object) {
      this.bboxHelper = new THREE.Box3Helper(new THREE.Box3().setFromObject(this.object), 0xe8b04d);
      this.scene.add(this.bboxHelper);
    } else if (!show && this.bboxHelper) {
      this.scene.remove(this.bboxHelper);
      this.bboxHelper.geometry.dispose();
      (this.bboxHelper.material as THREE.Material).dispose();
      this.bboxHelper = null;
    }
  }

  /**
   * Draws the geometry an issue points at: edges as lines, faces as bright
   * triangles, vertices as points. Overlays sit on top of the model
   * (depthTest off) so they stay visible from any angle.
   */
  showIssue(issue: MeshIssue): void {
    const group = this.buildOverlay(issue);
    if (group === null) return;
    this.clearOverlay(issue.id);
    this.overlays.set(issue.id, group);
    this.scene.add(group);
  }

  setIssueVisible(issueId: string, visible: boolean): void {
    this.overlays.get(issueId)?.traverse((obj) => {
      obj.visible = visible;
    });
  }

  clearIssue(issueId: string): void {
    this.clearOverlay(issueId);
  }

  clearIssues(): void {
    for (const id of [...this.overlays.keys()]) this.clearOverlay(id);
  }

  /** Tweens the camera onto the geometry of one issue. */
  focusIssue(issueId: string): void {
    const group = this.overlays.get(issueId);
    if (group === undefined || !group.visible) return;
    const box = new THREE.Box3().setFromObject(group);
    if (box.isEmpty()) return;
    this.focusOn(box);
  }

  /** Number of connected face components found in the loaded geometry. */
  componentCount(): number {
    return this.components.length;
  }

  /**
   * Shows only the faces of one connected component, or everything again
   * when index is null.
   */
  setIsolatedComponent(index: number | null): void {
    if (!this.mesh) return;
    this.isolatedComponent = index;
    this.applyIsolation();
  }

  private clearOverlay(issueId: string): void {
    const group = this.overlays.get(issueId);
    if (group === undefined) return;
    this.scene.remove(group);
    group.traverse((obj) => {
      if (
        obj instanceof THREE.Mesh ||
        obj instanceof THREE.LineSegments ||
        obj instanceof THREE.Points
      ) {
        obj.geometry.dispose();
        const material = obj.material;
        if (Array.isArray(material)) {
          for (const m of material) m.dispose();
        } else {
          material.dispose();
        }
      }
    });
    this.overlays.delete(issueId);
  }

  private buildOverlay(issue: MeshIssue): THREE.Group | null {
    const color = SEVERITY_COLORS[issue.severity] ?? SEVERITY_COLORS.info;
    const group = new THREE.Group();
    group.name = `issue-overlay:${issue.id}`;

    const segments = issue.affectedEdgeSegments ?? [];
    if (segments.length > 0) {
      const positions = new Float32Array(segments.length * 6);
      segments.forEach((seg, i) => {
        positions.set(seg, i * 6);
      });
      const geometry = new THREE.BufferGeometry();
      geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3));
      const lines = new THREE.LineSegments(
        geometry,
        new THREE.LineBasicMaterial({ color, depthTest: false, transparent: true }),
      );
      lines.renderOrder = 20;
      group.add(lines);
    }

    const triangles = issue.affectedFaceTriangles ?? [];
    if (triangles.length > 0) {
      const positions = new Float32Array(triangles.length * 9);
      triangles.forEach((tri, i) => {
        positions.set(tri, i * 9);
      });
      const geometry = new THREE.BufferGeometry();
      geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3));
      const mesh = new THREE.Mesh(
        geometry,
        new THREE.MeshBasicMaterial({
          color,
          depthTest: false,
          transparent: true,
          opacity: 0.9,
          side: THREE.DoubleSide,
        }),
      );
      mesh.renderOrder = 10;
      group.add(mesh);
    }

    const vertices = issue.affectedVertexPositions ?? [];
    if (vertices.length > 0) {
      const positions = new Float32Array(vertices.length * 3);
      vertices.forEach((pos, i) => {
        positions.set(pos, i * 3);
      });
      const geometry = new THREE.BufferGeometry();
      geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3));
      const points = new THREE.Points(
        geometry,
        new THREE.PointsMaterial({ color, depthTest: false, size: 8, sizeAttenuation: false }),
      );
      points.renderOrder = 20;
      group.add(points);
    }

    return group.children.length > 0 ? group : null;
  }

  private focusOn(box: THREE.Box3): void {
    const center = box.getCenter(new THREE.Vector3());
    const radius = Math.max(box.getSize(new THREE.Vector3()).length() / 2, 1e-6);
    const active = this.controls.object;
    const direction = active.position.clone().sub(this.controls.target);
    if (direction.lengthSq() < 1e-12) direction.set(1, 0.7, 1);
    direction.normalize();

    let distance: number;
    if (active instanceof THREE.PerspectiveCamera) {
      distance = (radius / Math.sin((active.fov * Math.PI) / 360)) * 1.35;
    } else {
      distance = radius * 4;
    }

    this.focusAnim = {
      startTarget: this.controls.target.clone(),
      endTarget: center.clone(),
      startPos: active.position.clone(),
      endPos: center.clone().addScaledVector(direction, distance),
      startedAt: performance.now(),
    };
  }

  private stepFocus(now: number): void {
    const anim = this.focusAnim;
    if (anim === null) return;
    const t = Math.min((now - anim.startedAt) / FOCUS_DURATION_MS, 1);
    const eased = t * t * (3 - 2 * t); // smoothstep
    const active = this.controls.object;
    active.position.lerpVectors(anim.startPos, anim.endPos, eased);
    this.controls.target.lerpVectors(anim.startTarget, anim.endTarget, eased);
    if (t >= 1) this.focusAnim = null;
  }

  /**
   * Connected components of the loaded geometry, via a union-find over faces
   * that share a vertex. Computed client-side so isolation works for every
   * format without engine support.
   */
  private computeComponents(): number[][] {
    if (this.mesh === null) {
      this.components = [];
      return [];
    }
    const geometry = this.mesh.geometry as THREE.BufferGeometry;
    const position = geometry.getAttribute('position');
    const faceCount = geometry.index ? geometry.index.count / 3 : position.count / 3;

    const parent = new Int32Array(faceCount);
    for (let i = 0; i < faceCount; i += 1) parent[i] = i;
    // typed array reads are number | undefined under noUncheckedIndexedAccess;
    // out-of-range indices cannot happen but the guard keeps types honest
    const getParent = (i: number): number => parent[i] ?? i;
    const find = (i: number): number => {
      let root = i;
      for (;;) {
        const next = getParent(root);
        if (next === root) break;
        root = next;
      }
      let walk = i;
      while (walk !== root) {
        const next = getParent(walk);
        parent[walk] = root;
        walk = next;
      }
      return root;
    };
    const union = (a: number, b: number): void => {
      const ra = find(a);
      const rb = find(b);
      if (ra !== rb) parent[ra] = rb;
    };

    // vertex key -> faces touching it; faces sharing a key get unioned
    const facesByVertex = new Map<string, number[]>();
    const vertexOf = (faceIndex: number, corner: number): [number, number, number] => {
      const i = geometry.index
        ? geometry.index.getX(faceIndex * 3 + corner)
        : faceIndex * 3 + corner;
      return [position.getX(i), position.getY(i), position.getZ(i)];
    };
    for (let face = 0; face < faceCount; face += 1) {
      for (let corner = 0; corner < 3; corner += 1) {
        const [x, y, z] = vertexOf(face, corner);
        const key = `${x.toFixed(6)},${y.toFixed(6)},${z.toFixed(6)}`;
        const bucket = facesByVertex.get(key);
        if (bucket === undefined) facesByVertex.set(key, [face]);
        else {
          const first = bucket[0] ?? face;
          for (const other of bucket) union(first, other);
          bucket.push(face);
        }
      }
    }

    const groups = new Map<number, number[]>();
    for (let face = 0; face < faceCount; face += 1) {
      const root = find(face);
      const bucket = groups.get(root);
      if (bucket === undefined) groups.set(root, [face]);
      else bucket.push(face);
    }
    this.components = [...groups.values()];
    return this.components;
  }

  private applyIsolation(): void {
    if (this.mesh === null) return;
    if (this.isolatedComponent === null || this.components.length === 0) {
      // restore the full geometry
      if (this.fullGeometry !== null) {
        this.mesh.geometry = this.fullGeometry;
        this.fullGeometry = null;
      }
      this.applyMode();
      return;
    }
    const component = this.components[this.isolatedComponent];
    if (component === undefined) return;

    if (this.fullGeometry === null) this.fullGeometry = this.mesh.geometry as THREE.BufferGeometry;
    const full = this.fullGeometry;
    const subset = new THREE.BufferGeometry();
    const position = full.getAttribute('position') as THREE.BufferAttribute;
    const normal = full.getAttribute('normal') as THREE.BufferAttribute | undefined;

    const positions: number[] = [];
    const normals: number[] = [];
    for (const face of component) {
      for (let corner = 0; corner < 3; corner += 1) {
        const i = full.index ? full.index.getX(face * 3 + corner) : face * 3 + corner;
        positions.push(position.getX(i), position.getY(i), position.getZ(i));
        if (normal !== undefined) normals.push(normal.getX(i), normal.getY(i), normal.getZ(i));
      }
    }
    subset.setAttribute('position', new THREE.Float32BufferAttribute(positions, 3));
    if (normal !== undefined)
      subset.setAttribute('normal', new THREE.Float32BufferAttribute(normals, 3));
    this.mesh.geometry = subset;
    this.applyMode();
  }

  /** Frames the whole model: target at its center, camera pulled back far enough. */
  fitCamera(): void {
    this.focusAnim = null;
    const center = this.boundingSphere.center.clone();
    const radius = Math.max(this.boundingSphere.radius, 1e-6);
    this.controls.target.copy(center);

    const direction = new THREE.Vector3(1, 0.7, 1).normalize();
    if (this.projection === 'perspective') {
      const distance = (radius / Math.sin((this.perspCamera.fov * Math.PI) / 360)) * 1.15;
      this.perspCamera.position.copy(center).addScaledVector(direction, distance);
      this.perspCamera.near = Math.max(radius / 1000, 1e-4);
      this.perspCamera.far = radius * 100;
    } else {
      this.orthoCamera.position.copy(center).addScaledVector(direction, radius * 4);
      this.orthoCamera.near = Math.max(radius / 1000, 1e-4);
      this.orthoCamera.far = radius * 100;
      this.orthoCamera.zoom = 1;
    }
    this.perspCamera.updateProjectionMatrix();
    this.orthoCamera.updateProjectionMatrix();
    this.controls.update();
  }

  info(): GeometryInfo {
    if (!this.mesh) {
      return {
        vertexCount: 0,
        faceCount: 0,
        boundingBox: { min: [0, 0, 0], max: [0, 0, 0], size: [0, 0, 0] },
      };
    }
    const geometry = this.mesh.geometry as THREE.BufferGeometry;
    const position = geometry.getAttribute('position');
    const faceCount = geometry.index ? geometry.index.count / 3 : position.count / 3;
    // setFromObject handles both regular and interleaved attribute buffers
    const box = new THREE.Box3().setFromObject(this.mesh);
    const min = box.min.toArray() as [number, number, number];
    const max = box.max.toArray() as [number, number, number];
    const size = [max[0] - min[0], max[1] - min[1], max[2] - min[2]] as [number, number, number];
    return { vertexCount: position.count, faceCount, boundingBox: { min, max, size } };
  }

  dispose(): void {
    this.disposed = true;
    cancelAnimationFrame(this.animationId);
    this.resizeObserver.disconnect();
    this.clearModel();
    this.clearNormalsLines();
    this.clearIssues();
    this.controls.dispose();
    this.renderer.dispose();
    this.renderer.domElement.remove();
  }

  private material(): THREE.MeshStandardMaterial {
    return new THREE.MeshStandardMaterial({
      color: MODEL_COLOR,
      flatShading: true,
      metalness: 0.05,
      roughness: 0.85,
    });
  }

  private applyMode(): void {
    if (!this.mesh) return;
    const material = this.mesh.material as THREE.MeshStandardMaterial;
    switch (this.mode) {
      case 'solid':
        material.wireframe = false;
        material.transparent = false;
        material.opacity = 1;
        material.depthWrite = true;
        material.side = THREE.FrontSide;
        break;
      case 'wireframe':
        material.wireframe = true;
        material.transparent = false;
        material.opacity = 1;
        material.depthWrite = true;
        material.side = THREE.FrontSide;
        break;
      case 'xray':
        material.wireframe = false;
        material.transparent = true;
        material.opacity = 0.28;
        material.depthWrite = false;
        material.side = THREE.DoubleSide;
        break;
      case 'normals':
        material.wireframe = false;
        material.transparent = true;
        material.opacity = 0.12;
        material.depthWrite = false;
        material.side = THREE.FrontSide;
        break;
    }
    material.needsUpdate = true;
    if (this.normalsLines !== null) this.normalsLines.visible = this.mode === 'normals';
  }

  /**
   * One line per face from its centre along its normal, built from the
   * position attribute alone so it works for indexed and unindexed geometry
   * alike. Hidden unless the normals mode is active.
   */
  private buildNormalsLines(): void {
    this.clearNormalsLines();
    if (this.mesh === null) return;

    const geometry = this.mesh.geometry as THREE.BufferGeometry;
    const position = geometry.getAttribute('position') as THREE.BufferAttribute;
    const faceCount = geometry.index ? geometry.index.count / 3 : position.count / 3;
    const positions: number[] = [];
    const a = new THREE.Vector3();
    const b = new THREE.Vector3();
    const c = new THREE.Vector3();
    const edge1 = new THREE.Vector3();
    const edge2 = new THREE.Vector3();
    const normal = new THREE.Vector3();
    const vertex = (i: number): THREE.Vector3 =>
      new THREE.Vector3(position.getX(i), position.getY(i), position.getZ(i));
    const scale = Math.max(this.boundingSphere.radius, 1e-6) * 0.06;

    for (let face = 0; face < faceCount; face += 1) {
      const i0 = geometry.index ? geometry.index.getX(face * 3) : face * 3;
      const i1 = geometry.index ? geometry.index.getX(face * 3 + 1) : face * 3 + 1;
      const i2 = geometry.index ? geometry.index.getX(face * 3 + 2) : face * 3 + 2;
      a.copy(vertex(i0));
      b.copy(vertex(i1));
      c.copy(vertex(i2));
      const center = a.clone().add(b).add(c).divideScalar(3);
      edge1.subVectors(b, a);
      edge2.subVectors(c, a);
      normal.crossVectors(edge1, edge2);
      if (normal.lengthSq() < 1e-24) continue;
      normal.normalize();
      positions.push(center.x, center.y, center.z);
      positions.push(
        center.x + normal.x * scale,
        center.y + normal.y * scale,
        center.z + normal.z * scale,
      );
    }
    if (positions.length === 0) return;

    const lineGeometry = new THREE.BufferGeometry();
    lineGeometry.setAttribute('position', new THREE.Float32BufferAttribute(positions, 3));
    this.normalsLines = new THREE.LineSegments(
      lineGeometry,
      new THREE.LineBasicMaterial({ color: 0x6fc2a8, depthTest: false, transparent: true }),
    );
    this.normalsLines.renderOrder = 15;
    this.normalsLines.visible = false;
    this.scene.add(this.normalsLines);
  }

  private clearNormalsLines(): void {
    if (this.normalsLines === null) return;
    this.scene.remove(this.normalsLines);
    this.normalsLines.geometry.dispose();
    (this.normalsLines.material as THREE.Material).dispose();
    this.normalsLines = null;
  }

  private clearModel(): void {
    if (this.object) {
      this.scene.remove(this.object);
      this.object.traverse((child) => {
        if (child instanceof THREE.Mesh) {
          child.geometry.dispose();
          const material = child.material;
          if (Array.isArray(material)) {
            for (const m of material) m.dispose();
          } else {
            material.dispose();
          }
        }
      });
      this.object = null;
      this.mesh = null;
    }
    if (this.bboxHelper) {
      this.scene.remove(this.bboxHelper);
      this.bboxHelper = null;
    }
  }

  private findFirstMesh(root: THREE.Object3D): THREE.Mesh | null {
    let found: THREE.Mesh | null = null;
    root.traverse((child) => {
      if (!found && child instanceof THREE.Mesh) found = child;
    });
    return found;
  }

  private resizeNearFar(): void {
    const radius = Math.max(this.boundingSphere.radius, 1e-6);
    for (const camera of [this.perspCamera, this.orthoCamera]) {
      camera.near = Math.max(radius / 1000, 1e-4);
      camera.far = radius * 100;
      camera.updateProjectionMatrix();
    }
  }

  private resize(): void {
    if (this.disposed) return;
    const width = this.container.clientWidth;
    const height = this.container.clientHeight;
    if (width === 0 || height === 0) return;
    this.renderer.setSize(width, height);
    const aspect = width / height;
    this.perspCamera.aspect = aspect;
    this.perspCamera.updateProjectionMatrix();
    const radius = Math.max(this.boundingSphere.radius, 1e-6);
    this.orthoCamera.left = -radius * aspect * 1.4;
    this.orthoCamera.right = radius * aspect * 1.4;
    this.orthoCamera.top = radius * 1.4;
    this.orthoCamera.bottom = -radius * 1.4;
    this.orthoCamera.updateProjectionMatrix();
  }

  private animate = (): void => {
    if (this.disposed) return;
    this.animationId = requestAnimationFrame(this.animate);
    this.stepFocus(performance.now());
    this.controls.update();
    this.renderer.render(this.scene, this.controls.object);
  };
}
