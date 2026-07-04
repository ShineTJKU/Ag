/**
 * 日志工具
 * 提供分级日志输出，开发环境默认 debug，生产环境默认 warn
 * 支持时间戳、tag 前缀及颜色化输出
 */

/** 日志级别 */
export type LogLevel = 'debug' | 'info' | 'warn' | 'error'

/** 日志级别权重，用于级别过滤 */
const LEVEL_WEIGHT: Record<LogLevel, number> = {
  debug: 0,
  info: 1,
  warn: 2,
  error: 3
}

/** 各级别对应的 console 方法 */
const LEVEL_METHOD: Record<LogLevel, 'debug' | 'info' | 'warn' | 'error'> = {
  debug: 'debug',
  info: 'info',
  warn: 'warn',
  error: 'error'
}

/** 各级别对应的标签颜色 */
const LEVEL_COLOR: Record<LogLevel, string> = {
  debug: '#909399',
  info: '#409EFF',
  warn: '#E6A23C',
  error: '#F56C6C'
}

/** tag 标签颜色 */
const TAG_COLOR = '#67C23A'

/** 时间戳颜色 */
const TIME_COLOR = '#909399'

/**
 * 判断是否为开发环境
 * 优先使用 import.meta.env.PROD（Vite），降级到 process.env.NODE_ENV
 */
function resolveIsDev(): boolean {
  try {
    const meta = import.meta as ImportMeta & { env?: { PROD?: boolean; DEV?: boolean } }
    if (meta.env) {
      if (typeof meta.env.PROD === 'boolean') return !meta.env.PROD
      if (typeof meta.env.DEV === 'boolean') return meta.env.DEV
    }
  } catch {
    // import.meta.env 不可用时降级
  }
  try {
    const g = globalThis as { process?: { env?: Record<string, string> } }
    if (g.process && g.process.env) {
      return g.process.env.NODE_ENV !== 'production'
    }
  } catch {
    // process 不可用
  }
  return false
}

/**
 * 格式化时间戳
 * @returns HH:mm:ss.SSS 格式时间戳
 */
function timestamp(): string {
  const d = new Date()
  const pad = (n: number, len = 2): string => String(n).padStart(len, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}.${pad(d.getMilliseconds(), 3)}`
}

/**
 * 日志工具类
 * 支持分级输出、tag 前缀、颜色化显示
 */
class Logger {
  private level: LogLevel
  private isDev: boolean

  constructor(level: LogLevel = 'info', isDev = false) {
    this.isDev = isDev
    this.level = level
  }

  /**
   * 设置日志级别
   * @param level 日志级别
   */
  setLevel(level: LogLevel): void {
    this.level = level
  }

  /**
   * 判断指定级别日志是否应输出
   * @param level 待判断的日志级别
   */
  private shouldLog(level: LogLevel): boolean {
    return LEVEL_WEIGHT[level] >= LEVEL_WEIGHT[this.level]
  }

  /**
   * 输出日志
   * @param level 日志级别
   * @param tag 标签
   * @param message 消息内容
   * @param args 附加参数
   */
  private log(level: LogLevel, tag: string, message: string, ...args: unknown[]): void {
    if (!this.shouldLog(level)) return

    const method = LEVEL_METHOD[level]
    const color = LEVEL_COLOR[level]
    const time = timestamp()
    const upperLevel = level.toUpperCase()

    // 颜色化输出：%c 应用 CSS 样式
    const prefix = `%c[${time}]%c [${upperLevel}]%c [${tag}]`
    const timeStyle = `color: ${TIME_COLOR};`
    const levelStyle = `color: ${color}; font-weight: bold;`
    const tagStyle = `color: ${TAG_COLOR}; font-weight: bold;`

    console[method](prefix, timeStyle, levelStyle, tagStyle, message, ...args)
  }

  /**
   * debug 级别日志
   * @param tag 标签
   * @param message 消息内容
   * @param args 附加参数
   */
  debug(tag: string, message: string, ...args: unknown[]): void {
    this.log('debug', tag, message, ...args)
  }

  /**
   * info 级别日志
   * @param tag 标签
   * @param message 消息内容
   * @param args 附加参数
   */
  info(tag: string, message: string, ...args: unknown[]): void {
    this.log('info', tag, message, ...args)
  }

  /**
   * warn 级别日志
   * @param tag 标签
   * @param message 消息内容
   * @param args 附加参数
   */
  warn(tag: string, message: string, ...args: unknown[]): void {
    this.log('warn', tag, message, ...args)
  }

  /**
   * error 级别日志
   * @param tag 标签
   * @param message 消息内容
   * @param args 附加参数
   */
  error(tag: string, message: string, ...args: unknown[]): void {
    this.log('error', tag, message, ...args)
  }
}

// 根据环境创建默认 logger 实例
const __isDev = resolveIsDev()
const __defaultLevel: LogLevel = __isDev ? 'debug' : 'warn'

export const logger: Logger = new Logger(__defaultLevel, __isDev)
export default logger
