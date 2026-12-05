// Measured desktop player layout: 41px side gutters, 30px column gap.
// Below 1080px the desktop canvas overflows instead of shrinking the video.
export function videoPageSize(viewportWidth: number, viewportHeight: number) {
  const rightWidth = viewportWidth >= 1681 ? 411 : 350
  const availableWidth = Math.min(viewportWidth, 2560) - rightWidth - 30 - 82
  const preferredWidth = Math.max(0, viewportHeight - 64) * 0.75 * 16 / 9
  const width = Math.max(668, Math.min(preferredWidth, availableWidth, 1694))
  return { width, height: width * 9 / 16 }
}
