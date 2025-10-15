import { createPinia } from 'pinia'

const pinia = createPinia()

export default pinia

// 导出所有 store
export { useUserStore } from './modules/user'
export { useTransactionStore } from './modules/transaction'
export { useAppStore } from './modules/app'
export { useCategoryStore } from './modules/category'

