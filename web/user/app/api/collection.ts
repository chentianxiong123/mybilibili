import api from './client'

export const collectionApi = {
  getUserCollections: (userId: number, page = 1, size = 20) => {
    return api.get(`/collection/user/${userId}?page=${page}&size=${size}`)
  },

  getCollectionById: (collectionId: number) => {
    return api.get(`/collection/${collectionId}`)
  },

  createCollection: (collectionData: any) => {
    const formData = new FormData()
    formData.append('name', collectionData.name)
    if (collectionData.description) {
      formData.append('description', collectionData.description)
    }
    formData.append('isPublic', collectionData.isPublic === false ? 'false' : 'true')
    if (collectionData.manuscriptIds && collectionData.manuscriptIds.length > 0) {
      const plainArray = Array.from(collectionData.manuscriptIds)
      formData.append('manuscriptIds', JSON.stringify(plainArray))
    }
    return api.post('/collection', formData)
  },

  updateCollection: (collectionId: number, collectionData: any) => {
    const formData = new FormData()
    if (collectionData.name) {
      formData.append('name', collectionData.name)
    }
    if (collectionData.description !== undefined) {
      formData.append('description', collectionData.description)
    }
    if (collectionData.cover) {
      formData.append('cover', collectionData.cover)
    }
    if (collectionData.isPublic !== undefined) {
      formData.append('isPublic', collectionData.isPublic === false ? 'false' : 'true')
    }
    return api.put(`/collection/${collectionId}`, formData)
  },

  deleteCollection: (collectionId: number) => {
    return api.delete(`/collection/${collectionId}`)
  },

  addManuscriptToCollection: (collectionId: number, manuscriptId: number, sortOrder: number) => {
    return api.post(`/collection/${collectionId}/manuscript/${manuscriptId}?order=${sortOrder}`)
  },

  removeManuscriptFromCollection: (collectionId: number, manuscriptId: number) => {
    return api.delete(`/collection/${collectionId}/manuscript/${manuscriptId}`)
  },

  /**
   * 调整合集内稿件顺序。
   *
   * 注意：后端 services/core/internal/social 没有排序接口。旧代码调用的
   * PUT /collection/{id}/manuscripts/order 会被 handleCollection 当成「更新合集」
   * 兜底处理，name 从 body 里取不到 → title/description 被写成空串，数据被清空。
   * 因此这里改为安全的本地 no-op：列表在 CollectionEditView 里已经乐观排好序，
   * 不发任何请求，避免破坏合集数据。后端补上排序接口后再在此处接真实 URL。
   */
  updateManuscriptOrder: async (collectionId: number, manuscriptOrders: any) => {
    return {
      code: 200,
      data: { collectionId, manuscriptOrders },
      message: '排序已在本地生效（后端暂无排序接口）'
    } as any
  },

  getCollectionManuscripts: (collectionId: number, page = 1, size = 20) => {
    return api.get(`/collection/${collectionId}/manuscripts?page=${page}&size=${size}`)
  },

  getMyCollections: () => {
    return api.get('/collection/my')
  }
}

export default collectionApi