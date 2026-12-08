import { createSignal } from "solid-js"
import { fetch } from "./fetch"

export interface AccountResponse {
	account: {
		onboardedAt: string | null
		disconnectedAt: string | null
		subscribedAt: string | null
		shareHistory: boolean
		historySyncedAt: string | null
		stateSyncedAt: string | null
		disconnectedReason: string
		disconnectedEvent: "" | "PARTNER_REMOVED" | "ACCOUNT_OFFBOARDED"
	}
	disconnected: boolean
	metaUnreachable: boolean
	heldWebhooks: number
}

const [account, setAccount] = createSignal<AccountResponse>()

export { account, setAccount }

export async function loadAccount() {
	const response = await fetch("/api/account")
	setAccount(await response.json())
}
