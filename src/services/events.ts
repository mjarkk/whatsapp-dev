import { create } from "zustand"

type Topic = "account" | "templates"

interface EventsState {
	versions: Record<Topic, number>
	bump: (topic: Topic) => void
}

// Components refetch when the server says their data changed outside the UI.
export const useEventsStore = create<EventsState>((set) => ({
	versions: { account: 0, templates: 0 },
	bump(topic) {
		set((state) => ({
			versions: { ...state.versions, [topic]: state.versions[topic] + 1 },
		}))
	},
}))
