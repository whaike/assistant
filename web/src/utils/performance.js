/**
 * 性能监控工具
 */

/**
 * 性能监控类
 */
class PerformanceMonitor {
  constructor() {
    this.marks = new Map()
    this.measures = []
  }

  /**
   * 标记时间点
   * @param {string} name - 标记名称
   */
  mark(name) {
    if (typeof performance !== 'undefined' && performance.mark) {
      performance.mark(name)
      this.marks.set(name, performance.now())
    }
  }

  /**
   * 测量两个标记之间的时间
   * @param {string} name - 测量名称
   * @param {string} startMark - 开始标记
   * @param {string} endMark - 结束标记
   * @returns {number} 时间（毫秒）
   */
  measure(name, startMark, endMark) {
    if (typeof performance !== 'undefined' && performance.measure) {
      try {
        performance.measure(name, startMark, endMark)
        const measure = performance.getEntriesByName(name)[0]
        if (measure) {
          this.measures.push({
            name,
            duration: measure.duration,
            startTime: measure.startTime,
            timestamp: Date.now()
          })
          return measure.duration
        }
      } catch (error) {
        console.warn('性能测量失败:', error)
      }
    }
    return 0
  }

  /**
   * 获取两个标记之间的时间
   * @param {string} startMark - 开始标记
   * @param {string} endMark - 结束标记
   * @returns {number} 时间（毫秒）
   */
  getDuration(startMark, endMark) {
    const start = this.marks.get(startMark)
    const end = this.marks.get(endMark)
    if (start !== undefined && end !== undefined) {
      return end - start
    }
    return 0
  }

  /**
   * 清除标记
   * @param {string} name - 标记名称
   */
  clearMark(name) {
    if (typeof performance !== 'undefined' && performance.clearMarks) {
      performance.clearMarks(name)
    }
    this.marks.delete(name)
  }

  /**
   * 清除测量
   * @param {string} name - 测量名称
   */
  clearMeasure(name) {
    if (typeof performance !== 'undefined' && performance.clearMeasures) {
      performance.clearMeasures(name)
    }
    this.measures = this.measures.filter(m => m.name !== name)
  }

  /**
   * 清除所有
   */
  clearAll() {
    if (typeof performance !== 'undefined') {
      performance.clearMarks()
      performance.clearMeasures()
    }
    this.marks.clear()
    this.measures = []
  }

  /**
   * 获取所有测量结果
   * @returns {Array} 测量列表
   */
  getMeasures() {
    return this.measures
  }

  /**
   * 获取页面加载性能
   * @returns {object} 性能指标
   */
  getPagePerformance() {
    if (typeof performance === 'undefined' || !performance.timing) {
      return null
    }

    const timing = performance.timing
    const navigation = performance.navigation || {}

    return {
      // DNS查询时间
      dnsTime: timing.domainLookupEnd - timing.domainLookupStart,
      // TCP连接时间
      tcpTime: timing.connectEnd - timing.connectStart,
      // 请求时间
      requestTime: timing.responseEnd - timing.requestStart,
      // 响应时间
      responseTime: timing.responseEnd - timing.responseStart,
      // DOM解析时间
      domParseTime: timing.domInteractive - timing.domLoading,
      // DOM完成时间
      domCompleteTime: timing.domComplete - timing.domInteractive,
      // 页面加载时间
      loadTime: timing.loadEventEnd - timing.navigationStart,
      // 白屏时间
      whiteScreenTime: timing.domLoading - timing.navigationStart,
      // 首屏时间
      firstScreenTime: timing.domContentLoadedEventEnd - timing.navigationStart,
      // 页面类型
      navigationType: navigation.type,
      // 重定向次数
      redirectCount: navigation.redirectCount || 0
    }
  }

  /**
   * 获取资源加载性能
   * @returns {Array} 资源列表
   */
  getResourcePerformance() {
    if (typeof performance === 'undefined' || !performance.getEntriesByType) {
      return []
    }

    const resources = performance.getEntriesByType('resource')
    return resources.map(resource => ({
      name: resource.name,
      type: resource.initiatorType,
      duration: resource.duration,
      size: resource.transferSize || 0,
      startTime: resource.startTime
    }))
  }

  /**
   * 获取长任务
   * @returns {Promise<Array>} 长任务列表
   */
  async getLongTasks() {
    if (typeof PerformanceObserver === 'undefined') {
      return []
    }

    return new Promise((resolve) => {
      const longTasks = []
      const observer = new PerformanceObserver((list) => {
        for (const entry of list.getEntries()) {
          longTasks.push({
            name: entry.name,
            duration: entry.duration,
            startTime: entry.startTime
          })
        }
      })

      try {
        observer.observe({ entryTypes: ['longtask'] })
        // 监听5秒后返回结果
        setTimeout(() => {
          observer.disconnect()
          resolve(longTasks)
        }, 5000)
      } catch (error) {
        resolve([])
      }
    })
  }

  /**
   * 监听FPS
   * @param {Function} callback - 回调函数
   * @returns {Function} 停止监听函数
   */
  monitorFPS(callback) {
    let lastTime = performance.now()
    let frames = 0
    let fps = 0
    let animationId

    const countFPS = (currentTime) => {
      frames++
      if (currentTime >= lastTime + 1000) {
        fps = Math.round((frames * 1000) / (currentTime - lastTime))
        frames = 0
        lastTime = currentTime
        callback(fps)
      }
      animationId = requestAnimationFrame(countFPS)
    }

    animationId = requestAnimationFrame(countFPS)

    // 返回停止监听函数
    return () => {
      if (animationId) {
        cancelAnimationFrame(animationId)
      }
    }
  }

  /**
   * 获取内存使用情况（仅Chrome）
   * @returns {object|null} 内存信息
   */
  getMemoryInfo() {
    if (typeof performance !== 'undefined' && performance.memory) {
      return {
        usedJSHeapSize: (performance.memory.usedJSHeapSize / 1048576).toFixed(2), // MB
        totalJSHeapSize: (performance.memory.totalJSHeapSize / 1048576).toFixed(2), // MB
        jsHeapSizeLimit: (performance.memory.jsHeapSizeLimit / 1048576).toFixed(2) // MB
      }
    }
    return null
  }

  /**
   * 导出性能报告
   * @returns {object} 完整的性能报告
   */
  exportReport() {
    return {
      pagePerformance: this.getPagePerformance(),
      resources: this.getResourcePerformance(),
      measures: this.getMeasures(),
      memory: this.getMemoryInfo(),
      timestamp: Date.now(),
      userAgent: navigator.userAgent
    }
  }
}

// 创建单例
const monitor = new PerformanceMonitor()

// 导出便捷方法
export const performanceMonitor = {
  mark: (name) => monitor.mark(name),
  measure: (name, startMark, endMark) => monitor.measure(name, startMark, endMark),
  getDuration: (startMark, endMark) => monitor.getDuration(startMark, endMark),
  clearMark: (name) => monitor.clearMark(name),
  clearMeasure: (name) => monitor.clearMeasure(name),
  clearAll: () => monitor.clearAll(),
  getMeasures: () => monitor.getMeasures(),
  getPagePerformance: () => monitor.getPagePerformance(),
  getResourcePerformance: () => monitor.getResourcePerformance(),
  getLongTasks: () => monitor.getLongTasks(),
  monitorFPS: (callback) => monitor.monitorFPS(callback),
  getMemoryInfo: () => monitor.getMemoryInfo(),
  exportReport: () => monitor.exportReport()
}

// 导出类
export default PerformanceMonitor

// 自动记录页面加载性能
if (typeof window !== 'undefined') {
  window.addEventListener('load', () => {
    setTimeout(() => {
      const pagePerf = monitor.getPagePerformance()
      if (pagePerf) {
        console.log('📊 页面性能指标:', pagePerf)
      }
    }, 0)
  })
}
