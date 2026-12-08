import { getUrl } from "./fetch"

export class EventsWebsocket {
	private closed = false
	private socket: WebSocket | null = null
	private onEvent: (data: any) => void
	private onReconnect: () => void
	private connects = 0

	// onReconnect runs when the connection comes back; events sent while it was down are lost.
	constructor(onEvent: (data: any) => void, onReconnect: () => void) {
		this.onEvent = onEvent
		this.onReconnect = onReconnect
	}

	async start() {
		if (this.socket) {
			throw "cannot start a Websocket twice"
		}

		while (true) {
			await new Promise((res) => {
				this.socket = new WebSocket(getUrl("/api/events", true))
				this.socket.onopen = () => {
					if (this.connects++ > 0) this.onReconnect()
				}
				this.socket.onmessage = (ev) => {
					if (this.closed) {
						return
					}
					this.onEvent(JSON.parse(ev.data))
				}
				this.socket.onclose = () => setTimeout(res, 5_000)
			})
			if (this.closed) {
				break
			}
		}
	}

	close() {
		this.closed = true
		this.socket?.close()
	}
}
