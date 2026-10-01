import { authStore } from './auth.svelte';
import { courseStore } from './course.svelte';

// Keep the course store in sync with the logged-in user. The course store hydrates itself
// from the persisted token (see `course.svelte.ts`), so nothing course related is touched
// here at module scope - that would break the store <-> service import cycle.
authStore.onUserChange = (user) => courseStore.setUser(user);

export { authStore, courseStore };
export * from './course-selection';
