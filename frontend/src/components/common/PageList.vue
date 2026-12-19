<template>
  <div class="page-list">
    <!-- 页面头部 -->
    <div class="page-list__header">
      <div class="page-list__title">
        <h2>{{ title }}</h2>
        <slot name="header-actions"></slot>
      </div>
      
      <!-- 搜索和筛选 -->
      <div class="page-list__filters" v-if="showFilters">
        <div class="page-list__search" v-if="showSearch">
          <input
            type="text"
            v-model="searchQuery"
            :placeholder="searchPlaceholder"
            class="search-input"
            @input="handleSearch"
          />
        </div>
        <slot name="filters"></slot>
      </div>
    </div>

    <!-- 批量操作 -->
    <div class="page-list__batch" v-if="showBatchActions && selectedItems.length > 0">
      <span class="batch-info">已选择 {{ selectedItems.length }} 项</span>
      <slot name="batch-actions" :selected="selectedItems"></slot>
    </div>

    <!-- 列表内容 -->
    <div class="page-list__content">
      <slot name="default" :items="items" :loading="loading" :selected="selectedItems">
        <!-- 默认列表渲染 -->
        <div v-if="loading" class="loading-state">
          <LoadingSpinner />
        </div>
        <div v-else-if="items.length === 0" class="empty-state">
          <EmptyState :message="emptyMessage" />
        </div>
        <div v-else class="list-items">
          <div
            v-for="item in items"
            :key="item[keyField]"
            class="list-item"
            :class="{ 'list-item--selected': isSelected(item) }"
            @click="handleItemClick(item)"
          >
            <input
              v-if="showSelection"
              type="checkbox"
              :checked="isSelected(item)"
              @change="toggleSelection(item)"
              @click.stop
              class="list-item__checkbox"
            />
            <slot name="item" :item="item">
              <div class="list-item__content">
                {{ item[labelField] || item[keyField] }}
              </div>
            </slot>
          </div>
        </div>
      </slot>
    </div>

    <!-- 分页 -->
    <div class="page-list__pagination" v-if="showPagination && totalPages > 1">
      <button
        class="pagination-btn"
        :disabled="currentPage === 1"
        @click="handlePageChange(currentPage - 1)"
      >
        上一页
      </button>
      <span class="pagination-info">
        第 {{ currentPage }} / {{ totalPages }} 页，共 {{ totalItems }} 项
      </span>
      <button
        class="pagination-btn"
        :disabled="currentPage === totalPages"
        @click="handlePageChange(currentPage + 1)"
      >
        下一页
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import LoadingSpinner from './LoadingSpinner.vue'
import EmptyState from './EmptyState.vue'

const props = defineProps({
  /**
   * 页面标题
   */
  title: {
    type: String,
    required: true
  },
  
  /**
   * 列表数据
   */
  items: {
    type: Array,
    default: () => []
  },
  
  /**
   * 加载状态
   */
  loading: {
    type: Boolean,
    default: false
  },
  
  /**
   * 是否显示搜索框
   */
  showSearch: {
    type: Boolean,
    default: true
  },
  
  /**
   * 搜索占位符
   */
  searchPlaceholder: {
    type: String,
    default: '搜索...'
  },
  
  /**
   * 是否显示筛选器
   */
  showFilters: {
    type: Boolean,
    default: true
  },
  
  /**
   * 是否显示分页
   */
  showPagination: {
    type: Boolean,
    default: true
  },
  
  /**
   * 当前页码
   */
  currentPage: {
    type: Number,
    default: 1
  },
  
  /**
   * 每页数量
   */
  pageSize: {
    type: Number,
    default: 20
  },
  
  /**
   * 总数量
   */
  totalItems: {
    type: Number,
    default: 0
  },
  
  /**
   * 是否显示批量操作
   */
  showBatchActions: {
    type: Boolean,
    default: false
  },
  
  /**
   * 是否显示选择框
   */
  showSelection: {
    type: Boolean,
    default: false
  },
  
  /**
   * 唯一标识字段
   */
  keyField: {
    type: String,
    default: 'id'
  },
  
  /**
   * 显示标签字段
   */
  labelField: {
    type: String,
    default: 'name'
  },
  
  /**
   * 空状态消息
   */
  emptyMessage: {
    type: String,
    default: '暂无数据'
  }
})

const emit = defineEmits([
  'search',
  'page-change',
  'item-click',
  'selection-change'
])

// 搜索查询
const searchQuery = ref('')

// 已选择的项目
const selectedItems = ref([])

// 计算总页数
const totalPages = computed(() => {
  return Math.ceil(props.totalItems / props.pageSize)
})

// 搜索处理（带防抖）
let searchTimeout = null
function handleSearch() {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    emit('search', searchQuery.value)
  }, 300)
}

// 页码变更
function handlePageChange(page) {
  emit('page-change', page)
}

// 项目点击
function handleItemClick(item) {
  emit('item-click', item)
}

// 判断是否已选择
function isSelected(item) {
  return selectedItems.value.some(
    selected => selected[props.keyField] === item[props.keyField]
  )
}

// 切换选择
function toggleSelection(item) {
  const index = selectedItems.value.findIndex(
    selected => selected[props.keyField] === item[props.keyField]
  )
  
  if (index > -1) {
    selectedItems.value.splice(index, 1)
  } else {
    selectedItems.value.push(item)
  }
  
  emit('selection-change', selectedItems.value)
}

// 清空选择
function clearSelection() {
  selectedItems.value = []
  emit('selection-change', selectedItems.value)
}

// 监听数据变化，清空选择
watch(() => props.items, () => {
  clearSelection()
})

// 暴露方法
defineExpose({
  clearSelection,
  selectedItems
})
</script>

<style scoped>
.page-list {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--bg-primary, #fff);
}

.page-list__header {
  padding: 20px 24px;
  border-bottom: 1px solid var(--border-color, #e5e7eb);
}

.page-list__title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.page-list__title h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary, #111827);
}

.page-list__filters {
  display: flex;
  gap: 12px;
  align-items: center;
}

.page-list__search {
  flex: 1;
  max-width: 400px;
}

.search-input {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: 6px;
  font-size: 14px;
  transition: border-color 0.2s;
}

.search-input:focus {
  outline: none;
  border-color: var(--primary-color, #3b82f6);
}

.page-list__batch {
  padding: 12px 24px;
  background: var(--bg-secondary, #f9fafb);
  border-bottom: 1px solid var(--border-color, #e5e7eb);
  display: flex;
  align-items: center;
  gap: 12px;
}

.batch-info {
  font-size: 14px;
  color: var(--text-secondary, #6b7280);
}

.page-list__content {
  flex: 1;
  overflow-y: auto;
  padding: 16px 24px;
}

.loading-state,
.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 300px;
}

.list-items {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.list-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.list-item:hover {
  border-color: var(--primary-color, #3b82f6);
  background: var(--bg-hover, #f9fafb);
}

.list-item--selected {
  border-color: var(--primary-color, #3b82f6);
  background: var(--bg-primary-light, #eff6ff);
}

.list-item__checkbox {
  width: 18px;
  height: 18px;
  cursor: pointer;
}

.list-item__content {
  flex: 1;
  font-size: 14px;
  color: var(--text-primary, #111827);
}

.page-list__pagination {
  padding: 16px 24px;
  border-top: 1px solid var(--border-color, #e5e7eb);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
}

.pagination-btn {
  padding: 8px 16px;
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: 6px;
  background: var(--bg-primary, #fff);
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.pagination-btn:hover:not(:disabled) {
  border-color: var(--primary-color, #3b82f6);
  color: var(--primary-color, #3b82f6);
}

.pagination-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.pagination-info {
  font-size: 14px;
  color: var(--text-secondary, #6b7280);
}
</style>
