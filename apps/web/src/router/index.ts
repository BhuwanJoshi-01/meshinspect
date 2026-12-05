import { createRouter, createWebHistory } from 'vue-router';

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'workspace',
      component: () => import('../features/workspace/WorkspaceView.vue'),
    },
    {
      path: '/inspect/:id',
      name: 'inspection',
      component: () => import('../features/inspection/InspectionView.vue'),
      props: true,
    },
  ],
});

export default router;
