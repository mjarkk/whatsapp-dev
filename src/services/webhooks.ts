import { createStore, reconcile } from "solid-js/store"
import { fetch } from "./fetch"

export interface Delivery {
	id: number
	time: number
	field: string
	kind: string
	phoneNumber: string
	status: "held" | "sending" | "delivered" | "failed"
	statusCode: number
	error: string
	payload: any
}

const [store, setStore] = createStore<{ deliveries: Array<Delivery> }>({
	deliveries: [],
})

export const deliveries = () => store.deliveries

// The server's cap, in go/lib/webhook/log.go.
const maxDeliveries = 500

// Events that arrive while loadDeliveries waits for the server, replayed over its answer.
let arrivedWhileLoading: Array<Delivery> | undefined

export async function loadDeliveries() {
	const arrived: Array<Delivery> = []
	arrivedWhileLoading = arrived
	try {
		const response = await fetch("/api/webhooks")
		setStore("deliveries", reconcile(await response.json(), { key: "id" }))
	} finally {
		if (arrivedWhileLoading === arrived) arrivedWhileLoading = undefined
	}
	arrived.forEach(applyDelivery)
}

export function upsertDelivery(delivery: Delivery) {
	arrivedWhileLoading?.push(delivery)
	applyDelivery(delivery)
}

function applyDelivery(delivery: Delivery) {
	const idx = store.deliveries.findIndex((d) => d.id === delivery.id)
	if (idx !== -1) {
		setStore("deliveries", idx, reconcile(delivery))
		return
	}
	setStore("deliveries", (list) => [...list, delivery].slice(-maxDeliveries))
}
