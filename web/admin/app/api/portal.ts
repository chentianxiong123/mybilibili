import api from './client'

export const portalAdminApi = {
  list: (kind: string, page = 1) => api.get('/admin/portal/entries', { params: { kind, page, size: 20 } }),
  save: (entry: any) => entry.id
    ? api.put('/admin/portal/entries', entry)
    : api.post('/admin/portal/entries', entry),
}
