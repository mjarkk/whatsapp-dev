import { createStore } from "solid-js/store"

type Topic = "account" | "templates"

// Components refetch when the server says their data changed outside the UI.
const [versions, setVersions] = createStore<Record<Topic, number>>({
	account: 0,
	templates: 0,
})

export { versions }

export const bump = (topic: Topic) => setVersions(topic, (v) => v + 1)
