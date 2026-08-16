export type RouteContextQuery = Record<string, string>

export function fixtureQuery(search = typeof window === 'undefined' ? '' : window.location.search, isDevelopment = import.meta.env.DEV): RouteContextQuery {
  return isDevelopment && new URLSearchParams(search).get('fixture') === '1' ? { fixture: '1' } : {}
}

/** Preserve development QA context across product links, never production fixture state. */
export function contextRoute(path: string, extra: RouteContextQuery = {}, search?: string, isDevelopment = import.meta.env.DEV) {
  const query = { ...fixtureQuery(search, isDevelopment), ...extra }
  return Object.keys(query).length ? { path, query } : { path }
}
