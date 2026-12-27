import { createContext, useContext, useState, type ReactNode } from 'react'

export type Locale = 'zh' | 'en' | 'ja'

const zh = {
  nav: {
    aria: '主导航',
    language: '界面语言',
    home: '主页',
    login: '登录',
    console: '控制台',
    logout: '退出',
  },
  admin: {
    login: '管理员登录',
    username: '用户名',
    password: '密码',
    enter: '进入控制台',
    running: '运行中',
    retry: '重试',
    version: '版本',
    users: '用户',
    cancel: '取消',
    failed: '请求失败，请重试',
  },
  ds: {
    configured: '已配置',
    apiKey: 'API Key',
    status: {
      200: '成功', 400: '请求无效', 401: '未授权', 402: '需要付款', 403: '禁止访问',
      404: '未找到', 429: '请求过于频繁', 500: '服务器内部错误', 502: '网关错误',
      503: '服务不可用', 504: '网关超时',
    } as Record<number, string>,
    unconfigured: '未配置',
    model: '模型',
    locked: '已锁定',
    save: '保存',
    toggle: '显示/隐藏',
    replace: '更换',
    test: '测试连通',
    unset: '未设置',
    setKey: '填写 Key',
    saved: '已保存',
    testing: '测试中…',
    failed: '连接失败',
    ready: '可用',
  },
  users: {
    title: '用户',
    add: '新增用户',
    new: '新增',
    username: '用户名',
    createdAt: '创建于',
    actions: '操作',
    reset: '重置密码',
    remove: '删除',
    confirmDelete: '确认删除',
    newFor: (u: string) => `为 ${u} 设置新密码`,
    newPassword: '新密码（6–72 字节）',
    initialPassword: '初始密码（6–72 字节）',
    newLabel: '新密码',
    initialLabel: '初始密码',
    confirm: '确认',
    create: '创建',
    created: (u: string) => `已创建 ${u}`,
    changed: (u: string) => `${u} 的密码已重置`,
    deleted: (u: string) => `已删除 ${u} 及其学习记录`,
  },
}

const en: typeof zh = {
  nav: {
    aria: 'Main navigation',
    language: 'Language',
    home: 'Home',
    login: 'Sign in',
    console: 'Console',
    logout: 'Sign out',
  },
  admin: {
    login: 'Admin Sign In',
    username: 'USERNAME',
    password: 'PASSWORD',
    enter: 'Enter Console',
    running: 'Running',
    retry: 'Retry',
    version: 'VERSION',
    users: 'USERS',
    cancel: 'Cancel',
    failed: 'Request failed. Try again.',
  },
  ds: {
    configured: 'Configured',
    apiKey: 'API Key',
    status: {
      200: 'OK', 400: 'Bad Request', 401: 'Unauthorized', 402: 'Payment Required',
      403: 'Forbidden', 404: 'Not Found', 429: 'Too Many Requests', 500: 'Internal Server Error',
      502: 'Bad Gateway', 503: 'Service Unavailable', 504: 'Gateway Timeout',
    },
    unconfigured: 'Not Configured',
    model: 'Model',
    locked: 'Locked',
    save: 'Save',
    toggle: 'Show/Hide',
    replace: 'Replace',
    test: 'Test',
    unset: 'Not set',
    setKey: 'Set Key',
    saved: 'Saved',
    testing: 'Testing…',
    failed: 'Connection failed',
    ready: 'ready',
  },
  users: {
    title: 'Users',
    add: 'New User',
    new: 'NEW',
    username: 'Username',
    createdAt: 'CREATED',
    actions: 'Actions',
    reset: 'Reset Password',
    remove: 'Delete',
    confirmDelete: 'Confirm',
    newFor: (u: string) => `New password for ${u}`,
    newPassword: 'New password (6–72 bytes)',
    initialPassword: 'Initial password (6–72 bytes)',
    newLabel: 'New password',
    initialLabel: 'Initial password',
    confirm: 'Confirm',
    create: 'Create',
    created: (u: string) => `Created ${u}`,
    changed: (u: string) => `Password reset for ${u}`,
    deleted: (u: string) => `Deleted ${u} and their history`,
  },
}

const ja: typeof zh = {
  nav: {
    aria: 'メインナビゲーション',
    language: '表示言語',
    home: 'ホーム',
    login: 'ログイン',
    console: 'コンソール',
    logout: 'ログアウト',
  },
  admin: {
    login: '管理者ログイン',
    username: 'ユーザー名',
    password: 'パスワード',
    enter: 'コンソールに入る',
    running: '稼働中',
    retry: '再試行',
    version: 'バージョン',
    users: 'ユーザー',
    cancel: 'キャンセル',
    failed: 'リクエストに失敗しました。もう一度お試しください',
  },
  ds: {
    configured: '設定済み',
    apiKey: 'API キー',
    status: {
      200: '成功', 400: '不正なリクエスト', 401: '認証エラー', 402: '支払いが必要です',
      403: 'アクセス禁止', 404: '未検出', 429: 'リクエスト過多', 500: 'サーバー内部エラー',
      502: 'ゲートウェイエラー', 503: 'サービス利用不可', 504: 'ゲートウェイタイムアウト',
    },
    unconfigured: '未設定',
    model: 'モデル',
    locked: '固定',
    save: '保存',
    toggle: '表示/非表示',
    replace: '変更',
    test: '接続テスト',
    unset: '未設定',
    setKey: 'キーを設定',
    saved: '保存しました',
    testing: 'テスト中…',
    failed: '接続失敗',
    ready: '利用可能',
  },
  users: {
    title: 'ユーザー',
    add: 'ユーザー追加',
    new: '新規',
    username: 'ユーザー名',
    createdAt: '作成日',
    actions: '操作',
    reset: 'パスワード変更',
    remove: '削除',
    confirmDelete: '削除を確認',
    newFor: (u: string) => `"${u}" の新しいパスワード`,
    newPassword: '新しいパスワード（6〜72バイト）',
    initialPassword: '初期パスワード（6〜72バイト）',
    newLabel: '新しいパスワード',
    initialLabel: '初期パスワード',
    confirm: '確定',
    create: '作成',
    created: (u: string) => `${u} を作成しました`,
    changed: (u: string) => `${u} のパスワードを変更しました`,
    deleted: (u: string) => `${u} と学習履歴を削除しました`,
  },
}

const catalogs = { zh, en, ja }
const storageKey = 'langshoot.lang'

function initialLocale(): Locale {
  try {
    const saved = localStorage.getItem(storageKey)
    if (saved === 'zh' || saved === 'en' || saved === 'ja') return saved
  } catch { /* Storage may be disabled. */ }
  for (const tag of navigator.languages?.length ? navigator.languages : [navigator.language]) {
    const prefix = tag.slice(0, 2).toLowerCase()
    if (prefix === 'zh' || prefix === 'en' || prefix === 'ja') return prefix
  }
  return 'en'
}

const I18n = createContext<{
  locale: Locale
  setLocale: (locale: Locale) => void
  t: typeof zh
} | null>(null)

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, select] = useState(initialLocale)
  function setLocale(value: Locale) {
    select(value)
    try {
      localStorage.setItem(storageKey, value)
    } catch { /* Keep the in-memory choice. */ }
  }
  return <I18n.Provider value={{ locale, setLocale, t: catalogs[locale] }}>{children}</I18n.Provider>
}

export function useI18n() {
  const value = useContext(I18n)
  if (!value) throw new Error('Missing I18nProvider')
  const {locale} = value
  const tr = (zh: string, en: string, ja: string) => ({zh, en, ja})[locale]
  return { ...value, tr }
}

const errors: Record<string, Record<Locale, string>> = {
  ROUTE_NOT_FOUND: { zh: '接口不存在', en: 'Endpoint not found', ja: '指定された API が見つかりません' },
  INTERNAL_ERROR: { zh: '服务端内部错误', en: 'Internal server error', ja: 'サーバー内部エラー' },
  USER_DELETED: { zh: '该账号已被管理员删除', en: 'This account was deleted by an administrator', ja: 'このアカウントは管理者に削除されました' },
  BAD_JSON: { zh: '请求 JSON 无效', en: 'Invalid JSON request', ja: 'リクエストの JSON が無効です' },
  UNAUTHORIZED: { zh: '请重新登录', en: 'Please sign in again', ja: '再度ログインしてください' },
  LOGIN_RATE_LIMITED: { zh: '登录尝试过于频繁，请稍后重试', en: 'Too many sign-in attempts. Try again later.', ja: 'ログイン試行回数が多すぎます。しばらくしてからお試しください' },
  INVALID_ADMIN_CREDENTIALS: { zh: '凭据不正确', en: 'Invalid administrator credentials', ja: '管理者のユーザー名またはパスワードが違います' },
  INVALID_CREDENTIALS: { zh: '用户名或密码错误', en: 'Incorrect username or password', ja: 'ユーザー名またはパスワードが違います' },
  INVALID_USERNAME: { zh: '用户名需为 1–32 位字母、数字或 _ . -', en: 'Use 1–32 letters, digits, or _ . - for the username', ja: 'ユーザー名には文字・数字または _ . - を1〜32文字使用してください' },
  DUPLICATE_USER: { zh: '用户名已存在', en: 'Username already exists', ja: 'このユーザー名は既に使われています' },
  USER_NOT_FOUND: { zh: '用户不存在', en: 'User not found', ja: 'ユーザーが見つかりません' },
  API_KEY_UNSET: { zh: '尚未配置 API Key', en: 'API key not configured', ja: 'API キーが設定されていません' },
  INVALID_KEY: { zh: 'Key 无效或已被吊销', en: 'Invalid or revoked API key', ja: 'API キーが無効または失効しています' },
  INVALID_PASSWORD: {zh:'密码需为 6–72 字节',en:'Use a password of 6–72 bytes.',ja:'パスワードは6〜72バイトで入力してください'},
  INVALID_KEY_INPUT: {zh:'请输入有效的 API Key',en:'Enter a valid API key.',ja:'有効な API キーを入力してください'},
  AI_BUSY: {zh:'请求过多，请稍后重试',en:'Too many requests. Try again shortly.',ja:'混み合っています。しばらくしてからお試しください'},
  UPSTREAM_ERROR: {zh:'模型服务请求失败',en:'The model service failed.',ja:'モデルの呼び出しに失敗しました'},
  TRACK_NOT_FOUND: {zh:'课程不存在',en:'Track not found',ja:'コースが見つかりません'},
  ITEM_NOT_FOUND: {zh:'学习条目不存在',en:'Item not found',ja:'学習項目が見つかりません'},
  INVALID_TRAP: {zh:'无效的读音陷阱',en:'Invalid reading filter',ja:'読みの条件が無効です'},
  INVALID_CATEGORY: {zh:'无效的分类',en:'Invalid category',ja:'分類が無効です'},
  INVALID_KIND: {zh:'无效的题型',en:'Invalid item type',ja:'問題の種類が無効です'},
  INVALID_MODE: {zh:'无效的模式',en:'Invalid mode',ja:'モードが無効です'},
  INVALID_ACTION: {zh:'无效的操作',en:'Invalid action',ja:'操作が無効です'},
  INVALID_LOCALE: {zh:'无效的语言',en:'Invalid language',ja:'言語が無効です'},
  ANSWER_TOO_LONG: {zh:'读音过长',en:'Reading too long',ja:'読みが長すぎます'},
  EMPTY_ANSWER: {zh:'请输入读音',en:'Enter a reading',ja:'読みを入力してください'},
  NOTE_TOO_LONG: {zh:'笔记不能超过 500 字',en:'Limit notes to 500 characters.',ja:'メモは500文字以内で入力してください'},
  BAD_FORMAT: { zh: '上游响应格式无效', en: 'Invalid upstream response format', ja: '上流サービスの応答形式が無効です' },
}

const upstream: Record<string, Record<'en' | 'ja', string>> = {
  '无法编码请求': { en: 'Could not encode the request', ja: 'リクエストをエンコードできませんでした' },
  '上游地址无效': { en: 'Invalid upstream URL', ja: '上流サービスの URL が無効です' },
  '无法连接上游服务或请求超时': { en: 'Could not connect to the upstream service or the request timed out', ja: '上流サービスに接続できないかタイムアウトしました' },
  '读取上游响应失败': { en: 'Could not read the upstream response', ja: '上流サービスの応答を読み取れませんでした' },
  '上游响应超过 2 MiB': { en: 'Upstream response exceeds 2 MiB', ja: '上流サービスの応答が 2 MiB を超えています' },
}

export function localizeApiError(code?: string, fallback?: string, locale: Locale = 'en'): string {
  if (locale === 'zh' && fallback) return fallback
  if (code === 'UPSTREAM_ERROR' && fallback && locale !== 'zh') return upstream[fallback]?.[locale] || errors.UPSTREAM_ERROR[locale]
  return (code && errors[code]?.[locale]) || fallback || catalogs[locale].admin.failed
}
