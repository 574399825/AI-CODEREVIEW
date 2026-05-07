<template>
  <el-container class="layout-wrapper">
    <!-- Sidebar -->
    <el-aside :width="isCollapsed ? '64px' : '220px'" class="sidebar">
      <div class="logo">
        <el-icon :size="24" color="#409eff"><MagicStick /></el-icon>
        <transition name="fade">
          <span v-if="!isCollapsed" class="logo-text">AI CodeReview Pro</span>
        </transition>
      </div>

      <el-scrollbar class="menu-scrollbar">
        <el-menu
          :default-active="activeMenu"
          :collapse="isCollapsed"
          :collapse-transition="false"
          background-color="#1a1d23"
          text-color="#a8adb8"
          active-text-color="#409eff"
          router
        >
          <el-menu-item index="/dashboard">
            <el-icon><DataAnalysis /></el-icon>
            <template #title>Dashboard</template>
          </el-menu-item>

          <el-menu-item index="/projects">
            <el-icon><FolderOpened /></el-icon>
            <template #title>项目管理</template>
          </el-menu-item>

          <el-menu-item index="/changes">
            <el-icon><Notification /></el-icon>
            <template #title>变更通知</template>
          </el-menu-item>

          <el-menu-item index="/reviews">
            <el-icon><Document /></el-icon>
            <template #title>审查记录</template>
          </el-menu-item>

          <el-menu-item index="/templates">
            <el-icon><Files /></el-icon>
            <template #title>项目模板</template>
          </el-menu-item>

          <el-menu-item index="/ai-configs">
            <el-icon><MagicStick /></el-icon>
            <template #title>AI 配置</template>
          </el-menu-item>

          <el-menu-item index="/sentinels">
            <el-icon><Bell /></el-icon>
            <template #title>项目哨兵</template>
          </el-menu-item>

          <el-menu-item index="/reports">
            <el-icon><Tickets /></el-icon>
            <template #title>报告配置</template>
          </el-menu-item>

          <el-divider class="menu-divider" />

          <el-menu-item index="/users">
            <el-icon><User /></el-icon>
            <template #title>用户管理</template>
          </el-menu-item>

          <el-menu-item index="/roles">
            <el-icon><UserFilled /></el-icon>
            <template #title>角色管理</template>
          </el-menu-item>

          <el-menu-item index="/logs">
            <el-icon><Memo /></el-icon>
            <template #title>系统日志</template>
          </el-menu-item>
        </el-menu>
      </el-scrollbar>
    </el-aside>

    <!-- Main area -->
    <el-container class="main-wrapper">
      <!-- Header -->
      <el-header class="header">
        <div class="header-left">
          <el-button
            link
            :icon="isCollapsed ? 'Expand' : 'Fold'"
            @click="isCollapsed = !isCollapsed"
            class="collapse-btn"
          />
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item>{{ currentTitle }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div class="header-right">
          <el-dropdown @command="handleCommand">
            <div class="avatar-wrapper">
              <el-avatar :size="32" :style="{ background: '#409eff', cursor: 'pointer' }">
                {{ userInfo?.username?.charAt(0).toUpperCase() }}
              </el-avatar>
              <span class="username">{{ userInfo?.username }}</span>
              <el-icon><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">
                  <el-icon><User /></el-icon> 个人信息
                </el-dropdown-item>
                <el-dropdown-item divided command="logout">
                  <el-icon><SwitchButton /></el-icon> 退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <!-- Content -->
      <el-main class="content">
        <router-view v-slot="{ Component }">
          <transition name="slide-fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isCollapsed = ref(false)
const userInfo = computed(() => authStore.userInfo)
const activeMenu = computed(() => '/' + route.path.split('/')[1])
const currentTitle = computed(() => (route.meta.title as string) ?? '')

async function handleCommand(command: string) {
  if (command === 'logout') {
    await ElMessageBox.confirm('确认退出登录？', '提示', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await authStore.logout()
    router.push('/login')
  }
}
</script>

<style scoped>
.layout-wrapper {
  height: 100vh;
  background: #f0f2f5;
}

.sidebar {
  background: #1a1d23;
  transition: width 0.3s ease;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.logo {
  height: 56px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 18px;
  border-bottom: 1px solid #2a2d35;
  white-space: nowrap;
  overflow: hidden;
}

.logo-text {
  font-size: 15px;
  font-weight: 700;
  color: #fff;
  letter-spacing: 0.3px;
}

.menu-scrollbar {
  flex: 1;
}

.el-menu {
  border-right: none !important;
}

.menu-divider {
  border-color: #2a2d35;
  margin: 8px 0;
}

.main-wrapper {
  flex: 1;
  overflow: hidden;
  flex-direction: column;
}

.header {
  height: 56px;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-right {
  display: flex;
  align-items: center;
}

.avatar-wrapper {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 6px;
  transition: background 0.2s;
}

.avatar-wrapper:hover {
  background: #f5f7fa;
}

.username {
  font-size: 14px;
  color: #303133;
}

.content {
  padding: 20px;
  overflow-y: auto;
  background: #f0f2f5;
}

.collapse-btn {
  font-size: 18px;
}

/* Transitions */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.slide-fade-enter-active {
  transition: all 0.2s ease-out;
}
.slide-fade-leave-active {
  transition: all 0.15s ease-in;
}
.slide-fade-enter-from {
  transform: translateX(10px);
  opacity: 0;
}
.slide-fade-leave-to {
  transform: translateX(-10px);
  opacity: 0;
}
</style>
