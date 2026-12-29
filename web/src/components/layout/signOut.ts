import { endpoints } from '@/api/endpoints'

/** Back to the public calendar, with a fresh page so nothing private stays in memory. */
export async function signOut() {
  try {
    await endpoints.logout()
  } catch {
    /* the session may already be gone */
  }
  window.location.assign('/')
}
