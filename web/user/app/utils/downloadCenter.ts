export type DownloadPlatformId =
  | 'android'
  | 'ios'
  | 'windows'
  | 'macos'
  | 'android-hd'
  | 'ipad'
  | 'car'
  | 'tv'

export interface DownloadPlatform {
  id: DownloadPlatformId
  label: string
  description: string
  icon: 'android' | 'apple' | 'windows' | 'car' | 'tv'
}

export const downloadPlatforms: readonly DownloadPlatform[] = [
  { id: 'android', label: '安卓版', description: '适用于 Android 手机', icon: 'android' },
  { id: 'ios', label: 'iPhone版', description: '适用于 iPhone', icon: 'apple' },
  { id: 'windows', label: 'Windows版', description: '适用于 Windows 电脑', icon: 'windows' },
  { id: 'macos', label: 'Mac版', description: '适用于 macOS 电脑', icon: 'apple' },
  { id: 'android-hd', label: '安卓HD版', description: '适用于 Android 平板', icon: 'android' },
  { id: 'ipad', label: 'iPad版', description: '适用于 iPad', icon: 'apple' },
  { id: 'car', label: '车机版', description: '适用于车载屏幕', icon: 'car' },
  { id: 'tv', label: 'TV版', description: '适用于电视', icon: 'tv' },
] as const

/** Package download URLs stay absent until this project publishes its own builds. */
export const downloadAvailability = Object.freeze({
  published: false,
  packageUrl: null as string | null,
  statusText: '安装包暂未发布',
})

export function getDownloadPlatform(id: string): DownloadPlatform {
  return downloadPlatforms.find(platform => platform.id === id) ?? downloadPlatforms[0]!
}
