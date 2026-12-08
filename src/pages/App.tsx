import { createEffect, Match, on, onCleanup, onMount, Switch } from "solid-js"
import { Chats } from "@/components/conversations/chats"
import { Templates } from "@/components/templates/templates"
import { Account } from "@/components/account/account"
import { ApiExamples } from "@/components/api/api"
import { addMessage, loadInfo, reloadConversations } from "@/services/state"
import { loadDeliveries, upsertDelivery } from "@/services/webhooks"
import { loadAccount } from "@/services/account"
import { bump, versions } from "@/services/events"
import { route } from "@/services/route"
import { EventsWebsocket } from "@/services/websocket"

export function App() {
	const load = () => {
		loadInfo()
		reloadConversations()
		loadDeliveries()
	}

	const reloadAll = () => {
		load()
		bump("account")
		bump("templates")
	}

	// Loaded here and not on the Account page: windowOpen in the chats needs onboardedAt.
	createEffect(on(() => versions.account, loadAccount))

	onMount(() => {
		load()

		const ws = new EventsWebsocket((data) => {
			if (data.type === "message") {
				addMessage(data.message)
			} else if (data.type === "webhook") {
				upsertDelivery(data.webhook)
			} else if (data.type === "account" || data.type === "templates") {
				bump(data.type)
			} else if (data.type === "conversations") {
				reloadConversations()
			} else if (data.type === "reset") {
				reloadAll()
			}
		}, reloadAll)
		ws.start()
		onCleanup(() => ws.close())
	})

	return (
		<div class="h-[100dvh] flex overflow-hidden bg-paper text-stone-900">
			<Switch>
				<Match when={route().section === "chats"}>
					<Chats selectedId={route().id} />
				</Match>
				<Match when={route().section === "templates"}>
					<Templates selectedId={route().id} />
				</Match>
				<Match when={route().section === "account"}>
					<Account />
				</Match>
				<Match when={route().section === "api"}>
					<ApiExamples selectedId={route().id} />
				</Match>
			</Switch>
		</div>
	)
}
