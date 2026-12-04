import api from './client'

export type PortalKind = 'activity' | 'course' | 'announcement' | 'rule'
export interface PortalEntry {
  id: number
  kind: PortalKind
  title: string
  summary: string
  content: string
  coverUrl: string
  category: string
  tags: string[]
  manuscriptId: number | null
  startsAt: string | null
  endsAt: string | null
  sortOrder: number
  published: boolean
  createdAt: string
  joined: boolean
}
export interface PortalVideo {
  id: number
  title: string
  description: string
  coverUrl: string
  author: string
  userId: number
  views: number
  duration: string
  uploadedAt: string
}
export const portalApi = {
  entries: (kind: PortalKind, page = 1, size = 20, mine = false) =>
    api.get('/portal/entries', { params: { kind, page, size, mine } }),
  participate: (id: number, joined: boolean) => joined
    ? api.post(`/portal/activities/${id}/participation`)
    : api.delete(`/portal/activities/${id}/participation`),
  videos: (section: 'music' | 'learning', sort: 'newest' | 'hot', page = 1, size = 12, keyword = '', categoryId = 0) =>
    api.get('/portal/videos', { params: { section, sort, page, size, keyword, categoryId } }),
}
