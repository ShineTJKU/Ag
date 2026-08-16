export interface DesignPlaceholder {
  title: string
  description: string
  binding: 'NOT_BOUND'
}

export function designPlaceholder(title: string, description: string): DesignPlaceholder {
  return { title, description, binding: 'NOT_BOUND' }
}

