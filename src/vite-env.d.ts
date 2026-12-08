/// <reference types="vite/client" />

// TypeScript 5.4's DOM types predate the View Transitions API.
interface Document {
	startViewTransition?(update: () => void): { ready: Promise<void> }
}
