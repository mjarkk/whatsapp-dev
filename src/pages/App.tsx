import { fetch } from "@/services/fetch"
import { Fragment, useEffect, useState } from "react"
import { Conversations } from "@/components/conversations/conversations"
import { Templates } from "@/components/templates/templates"
import { Test } from "@/components/test/test"
import { Account } from "@/components/account/account"
import { State, useConversationsStore } from "@/services/state"
import { EventsWebsocket } from "@/services/websocket"
import { useEventsStore } from "@/services/events"

export function App() {
	const [state, setState] = useState<State>({
		graphToken: "",
		appSecret: "",
		phoneNumber: "",
		phoneNumberID: "",
		webhookURL: "",
		appID: "",
		wabaID: "",
		businessID: "",
		displayName: "",
	})

	const getData = async () => {
		const stateResponse = await fetch("/api/info")
		setState(await stateResponse.json())
	}

	useEffect(() => {
		getData()
	}, [])

	return (
		<div>
			<div p-5 bg-zinc-900>
				<h1 m-0>Whatsapp Dev</h1>
				<p m-0>
					{state.displayName} · +{state.phoneNumber}{" "}
					<span italic text-zinc-400>
						(phone number id: {state.phoneNumberID}, WABA id: {state.wabaID},
						app id: {state.appID})
					</span>
				</p>
			</div>

			<Account state={state} />

			<Test state={state} />

			<Templates />

			<Conversations />

			<WebsocketHandler />
		</div>
	)
}

function WebsocketHandler() {
	const { addMessage } = useConversationsStore()
	const { bump } = useEventsStore()

	useEffect(() => {
		const ws = new EventsWebsocket((data) => {
			console.log("websocket message:", data)
			if (data.type === "message") {
				addMessage(data.message)
			} else if (data.type === "account" || data.type === "templates") {
				bump(data.type)
			}
		})
		ws.start()
		return () => ws.close()
	}, [])

	return <Fragment></Fragment>
}
