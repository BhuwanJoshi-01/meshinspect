import { describe, expect, it } from 'vitest';
import { formatBytes, formatOf } from './meshes.ts';

describe('formatOf', () => {
  it('accepts the supported extensions case-insensitively', () => {
    expect(formatOf('model.stl')).toBe('stl');
    expect(formatOf('MODEL.OBJ')).toBe('obj');
    expect(formatOf('scan.PLY')).toBe('ply');
  });

  it('rejects everything else', () => {
    expect(formatOf('model.txt')).toBeNull();
    expect(formatOf('noextension')).toBeNull();
    expect(formatOf('model.stl.exe')).toBeNull();
  });
});

describe('formatBytes', () => {
  it('scales through the units', () => {
    expect(formatBytes(512)).toBe('512 B');
    expect(formatBytes(2048)).toBe('2.0 KB');
    expect(formatBytes(5 * 1024 * 1024)).toBe('5.0 MB');
  });
});
