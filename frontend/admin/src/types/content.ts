export interface Subject {
  id: string
  name: string
  icon: string | null
  description: string | null
  color: string | null
  sort: number
  catalogCount: number
  courseCount: number
  routeCount: number
  questionCount: number
}

export interface SubjectPayload {
  name: string
  icon?: string | null
  description?: string | null
  color?: string | null
  sort?: number | null
}

export interface SubjectStats {
  totalSubjects: number
  withCatalogs: number
  totalCatalogs: number
  totalQuestions: number
}

export interface Catalog {
  id: string
  subjectId: string
  subjectName: string
  name: string
  icon: string | null
  sort: number
  questionCount: number
}

export interface CatalogPayload {
  name?: string
  icon?: string | null
  sort?: number | null
}
