// 共享常量定义

// 交易类型
export const TRANSACTION_TYPE = {
  INCOME: 'income',
  EXPENSE: 'expense'
}

// AI处理状态
export const AI_PROCESSING_STATUS = {
  PENDING: 'pending',
  PROCESSING: 'processing',
  COMPLETED: 'completed',
  FAILED: 'failed'
}

// 家庭角色
export const FAMILY_ROLE = {
  OWNER: 'owner',
  ADULT: 'adult',
  CHILD: 'child'
}

// 预算周期
export const PERIOD_TYPE = {
  MONTH: 'month',
  HALF_YEAR: 'half_year',
  YEAR: 'year'
}

// 支付方式
export const PAYMENT_METHOD = {
  ALIPAY: 'alipay',
  WECHAT: 'wechat',
  CASH: 'cash',
  BANK_CARD: 'bank_card',
  OTHER: 'other'
}

// 错误码
export const ERROR_CODE = {
  SUCCESS: 0,
  SYSTEM_ERROR: 1001,
  INVALID_PARAMS: 1002,
  UNAUTHORIZED: 2001,
  TOKEN_EXPIRED: 2002,
  TOKEN_INVALID: 2003,
  PERMISSION_DENIED: 2004,
  USER_NOT_FOUND: 2005,
  PASSWORD_INCORRECT: 2006,
  USER_EXISTS: 2007,
  RECORD_NOT_FOUND: 3001,
  AI_SERVICE_ERROR: 4001
}

