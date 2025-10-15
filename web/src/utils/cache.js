/**
 * 缓存管理工具
 * 支持localStorage、sessionStorage和内存缓存
 */

// 缓存类型
export const CacheType = {
  LOCAL: 'localStorage',
  SESSION: 'sessionStorage',
  MEMORY: 'memory'
}

// 内存缓存对象
const memoryCache = new Map()

// 默认过期时间（毫秒）
const DEFAULT_EXPIRE_TIME = 1000 * 60 * 60 * 24 // 24小时

/**
 * 缓存管理类
 */
class CacheManager {
  constructor(type = CacheType.LOCAL) {
    this.type = type
    this.storage = this._getStorage()
  }

  /**
   * 获取存储对象
   */
  _getStorage() {
    switch (this.type) {
      case CacheType.LOCAL:
        return typeof window !== 'undefined' ? window.localStorage : null
      case CacheType.SESSION:
        return typeof window !== 'undefined' ? window.sessionStorage : null
      case CacheType.MEMORY:
        return memoryCache
      default:
        return null
    }
  }

  /**
   * 生成缓存键
   */
  _getKey(key) {
    return `cache_${key}`
  }

  /**
   * 设置缓存
   * @param {string} key - 缓存键
   * @param {any} value - 缓存值
   * @param {number} expire - 过期时间（毫秒），0表示永不过期
   */
  set(key, value, expire = DEFAULT_EXPIRE_TIME) {
    const cacheKey = this._getKey(key)
    const data = {
      value,
      expire: expire === 0 ? 0 : Date.now() + expire,
      createTime: Date.now()
    }

    try {
      if (this.type === CacheType.MEMORY) {
        this.storage.set(cacheKey, data)
      } else if (this.storage) {
        this.storage.setItem(cacheKey, JSON.stringify(data))
      }
      return true
    } catch (error) {
      console.error('缓存设置失败:', error)
      return false
    }
  }

  /**
   * 获取缓存
   * @param {string} key - 缓存键
   * @param {any} defaultValue - 默认值
   * @returns {any} 缓存值或默认值
   */
  get(key, defaultValue = null) {
    const cacheKey = this._getKey(key)

    try {
      let data
      if (this.type === CacheType.MEMORY) {
        data = this.storage.get(cacheKey)
      } else if (this.storage) {
        const item = this.storage.getItem(cacheKey)
        data = item ? JSON.parse(item) : null
      }

      if (!data) {
        return defaultValue
      }

      // 检查是否过期
      if (data.expire !== 0 && data.expire < Date.now()) {
        this.remove(key)
        return defaultValue
      }

      return data.value
    } catch (error) {
      console.error('缓存获取失败:', error)
      return defaultValue
    }
  }

  /**
   * 检查缓存是否存在且未过期
   * @param {string} key - 缓存键
   * @returns {boolean}
   */
  has(key) {
    const cacheKey = this._getKey(key)

    try {
      let data
      if (this.type === CacheType.MEMORY) {
        data = this.storage.get(cacheKey)
      } else if (this.storage) {
        const item = this.storage.getItem(cacheKey)
        data = item ? JSON.parse(item) : null
      }

      if (!data) {
        return false
      }

      // 检查是否过期
      if (data.expire !== 0 && data.expire < Date.now()) {
        this.remove(key)
        return false
      }

      return true
    } catch (error) {
      return false
    }
  }

  /**
   * 删除缓存
   * @param {string} key - 缓存键
   */
  remove(key) {
    const cacheKey = this._getKey(key)

    try {
      if (this.type === CacheType.MEMORY) {
        this.storage.delete(cacheKey)
      } else if (this.storage) {
        this.storage.removeItem(cacheKey)
      }
      return true
    } catch (error) {
      console.error('缓存删除失败:', error)
      return false
    }
  }

  /**
   * 清空所有缓存
   */
  clear() {
    try {
      if (this.type === CacheType.MEMORY) {
        this.storage.clear()
      } else if (this.storage) {
        // 只清除cache_前缀的项
        const keys = Object.keys(this.storage)
        keys.forEach(key => {
          if (key.startsWith('cache_')) {
            this.storage.removeItem(key)
          }
        })
      }
      return true
    } catch (error) {
      console.error('缓存清空失败:', error)
      return false
    }
  }

  /**
   * 获取缓存信息
   * @param {string} key - 缓存键
   * @returns {object} 缓存信息
   */
  getInfo(key) {
    const cacheKey = this._getKey(key)

    try {
      let data
      if (this.type === CacheType.MEMORY) {
        data = this.storage.get(cacheKey)
      } else if (this.storage) {
        const item = this.storage.getItem(cacheKey)
        data = item ? JSON.parse(item) : null
      }

      if (!data) {
        return null
      }

      return {
        key,
        createTime: data.createTime,
        expire: data.expire,
        isExpired: data.expire !== 0 && data.expire < Date.now(),
        remainingTime: data.expire === 0 ? Infinity : Math.max(0, data.expire - Date.now())
      }
    } catch (error) {
      return null
    }
  }

  /**
   * 清理过期缓存
   */
  cleanExpired() {
    try {
      if (this.type === CacheType.MEMORY) {
        for (const [key, data] of this.storage.entries()) {
          if (data.expire !== 0 && data.expire < Date.now()) {
            this.storage.delete(key)
          }
        }
      } else if (this.storage) {
        const keys = Object.keys(this.storage)
        keys.forEach(key => {
          if (key.startsWith('cache_')) {
            try {
              const item = this.storage.getItem(key)
              const data = JSON.parse(item)
              if (data.expire !== 0 && data.expire < Date.now()) {
                this.storage.removeItem(key)
              }
            } catch (e) {
              // 忽略解析错误
            }
          }
        })
      }
      return true
    } catch (error) {
      console.error('清理过期缓存失败:', error)
      return false
    }
  }

  /**
   * 获取缓存大小（仅localStorage和sessionStorage）
   * @returns {number} 大小（KB）
   */
  getSize() {
    if (this.type === CacheType.MEMORY) {
      return this.storage.size
    }

    if (!this.storage) {
      return 0
    }

    try {
      let size = 0
      const keys = Object.keys(this.storage)
      keys.forEach(key => {
        if (key.startsWith('cache_')) {
          size += this.storage.getItem(key).length
        }
      })
      return (size / 1024).toFixed(2) // KB
    } catch (error) {
      return 0
    }
  }
}

// 创建默认实例
export const localCache = new CacheManager(CacheType.LOCAL)
export const sessionCache = new CacheManager(CacheType.SESSION)
export const memoryCache = new CacheManager(CacheType.MEMORY)

// 导出类
export default CacheManager

// 便捷方法
export const cache = {
  // 设置
  set: (key, value, expire) => localCache.set(key, value, expire),
  // 获取
  get: (key, defaultValue) => localCache.get(key, defaultValue),
  // 检查
  has: (key) => localCache.has(key),
  // 删除
  remove: (key) => localCache.remove(key),
  // 清空
  clear: () => localCache.clear(),
  // 信息
  getInfo: (key) => localCache.getInfo(key),
  // 清理过期
  cleanExpired: () => localCache.cleanExpired(),
  // 大小
  getSize: () => localCache.getSize()
}
