// Breakpoints use the CSS viewport; available space excludes the scrollbar.
// Reserve the header, title and controls before fitting the 16:9 video.
export function videoPageSize(viewportWidth: number, viewportHeight: number, contentWidth = viewportWidth) {
  const rightWidth = viewportWidth >= 1681 ? 411 : 350
  const availableWidth = Math.max(contentWidth, 1100) - rightWidth - 30 - 82
  const reservedHeight = viewportWidth > 1690 ? 318 : 308
  const preferredWidth = Math.floor((viewportHeight - reservedHeight) * 16 / 9)
  const width = Math.max(668, Math.min(preferredWidth, availableWidth, 1694))
  return { width, height: Math.round(width * 9 / 16) }
}
