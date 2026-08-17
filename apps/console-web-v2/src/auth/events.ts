export type AuthFailureStatus = 401 | 403

type AuthFailureListener = (status: AuthFailureStatus) => void

const listeners = new Set<AuthFailureListener>()

export function onAuthFailure(listener: AuthFailureListener): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function emitAuthFailure(status: AuthFailureStatus): void {
  for (const listener of listeners) listener(status)
}
