import { createRouter, createWebHistory } from 'vue-router'
import NProgress from 'nprogress'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/LoginView.vue'),
      meta: { guest: true },
    },
    {
      path: '/',
      component: () => import('@/layout/MainLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          redirect: '/dashboard',
        },
        {
          path: 'dashboard',
          name: 'Dashboard',
          component: () => import('@/views/dashboard/DashboardView.vue'),
          meta: { title: 'Dashboard', icon: 'DataAnalysis' },
        },
        {
          path: 'projects',
          name: 'Projects',
          component: () => import('@/views/projects/ProjectsView.vue'),
          meta: { title: '项目管理', icon: 'FolderOpened' },
        },
        {
          path: 'projects/:id',
          name: 'ProjectDetail',
          component: () => import('@/views/projects/ProjectDetailView.vue'),
          meta: { title: '项目详情' },
        },
        {
          path: 'changes',
          name: 'Changes',
          component: () => import('@/views/changes/ChangesView.vue'),
          meta: { title: '变更通知', icon: 'Bell' },
        },
        {
          path: 'reviews',
          name: 'Reviews',
          component: () => import('@/views/reviews/ReviewsView.vue'),
          meta: { title: '审查记录', icon: 'Document' },
        },
        {
          path: 'reviews/:id',
          name: 'ReviewDetail',
          component: () => import('@/views/reviews/ReviewDetailView.vue'),
          meta: { title: '审查详情' },
        },
        {
          path: 'templates',
          name: 'Templates',
          component: () => import('@/views/templates/TemplatesView.vue'),
          meta: { title: '项目模板', icon: 'Files' },
        },
        {
          path: 'ai-configs',
          name: 'AIConfigs',
          component: () => import('@/views/ai-configs/AIConfigsView.vue'),
          meta: { title: 'AI 配置', icon: 'MagicStick' },
        },
        {
          path: 'sentinels',
          name: 'Sentinels',
          component: () => import('@/views/sentinels/SentinelsView.vue'),
          meta: { title: '项目哨兵', icon: 'Bell' },
        },
        {
          path: 'reports',
          name: 'Reports',
          component: () => import('@/views/reports/ReportsView.vue'),
          meta: { title: '报告配置', icon: 'Tickets' },
        },
        {
          path: 'users',
          name: 'Users',
          component: () => import('@/views/users/UsersView.vue'),
          meta: { title: '用户管理', icon: 'User' },
        },
        {
          path: 'roles',
          name: 'Roles',
          component: () => import('@/views/roles/RolesView.vue'),
          meta: { title: '角色管理', icon: 'UserFilled' },
        },
        {
          path: 'logs',
          name: 'Logs',
          component: () => import('@/views/logs/LogsView.vue'),
          meta: { title: '系统日志', icon: 'Memo' },
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/dashboard',
    },
  ],
})

router.beforeEach((to, _from, next) => {
  NProgress.start()
  const token = localStorage.getItem('access_token')
  if (to.meta.requiresAuth && !token) {
    next('/login')
  } else if (to.meta.guest && token) {
    next('/dashboard')
  } else {
    next()
  }
})

router.afterEach(() => NProgress.done())

export default router
