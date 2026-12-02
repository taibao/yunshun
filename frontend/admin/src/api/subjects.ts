import type { PageResult } from '@yunshu/shared'
import { adminApi } from './index'
import type { Catalog, CatalogPayload, Subject, SubjectPayload, SubjectStats } from '@/types/content'

export interface SubjectQuery {
  keyword?: string
  page?: number
  pageSize?: number
}

export function listSubjects(params: SubjectQuery): Promise<PageResult<Subject>> {
  return adminApi.get<PageResult<Subject>>('/subjects', params)
}

export function getSubjectStats(): Promise<SubjectStats> {
  return adminApi.get<SubjectStats>('/subjects/stats')
}

export function createSubject(payload: SubjectPayload): Promise<Subject> {
  return adminApi.post<Subject>('/subjects', payload)
}

export function updateSubject(id: string, payload: SubjectPayload): Promise<Subject> {
  return adminApi.put<Subject>(`/subjects/${id}`, payload)
}

export function deleteSubject(id: string): Promise<{ deleted: boolean }> {
  return adminApi.delete<{ deleted: boolean }>(`/subjects/${id}`)
}

export function listSubjectCatalogs(
  subjectId: string,
  params: { page?: number; pageSize?: number } = {}
): Promise<PageResult<Catalog>> {
  return adminApi.get<PageResult<Catalog>>(`/subjects/${subjectId}/catalogs`, params)
}

export function createCatalog(subjectId: string, payload: CatalogPayload): Promise<Catalog> {
  return adminApi.post<Catalog>(`/subjects/${subjectId}/catalogs`, payload)
}

export function updateCatalog(id: string, payload: CatalogPayload): Promise<Catalog> {
  return adminApi.put<Catalog>(`/catalogs/${id}`, payload)
}

export function deleteCatalog(id: string): Promise<{ deleted: boolean }> {
  return adminApi.delete<{ deleted: boolean }>(`/catalogs/${id}`)
}

export function sortCatalog(id: string, direction: 'up' | 'down'): Promise<{ catalogs: Catalog[] }> {
  return adminApi.patch<{ catalogs: Catalog[] }>(`/catalogs/${id}/sort`, { direction })
}
