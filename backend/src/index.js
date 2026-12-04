
import { DurableObject } from "cloudflare:workers";

export default {
    async fetch(request, env) {
        const url = new URL(request.url);

        if (request.headers.get("Upgrade")?.toLowerCase() !== "websocket") {
            return new Response("Linetty WebSocket server", {
                status: 426
            });
        }

        const parts = url.pathname.split("/");
        const room = decodeURIComponent(parts[2] || "general");

        if (!/^[a-zA-Z0-9_-]{1,32}$/.test(room)) {
            return new Response("Invalid room name", {
                status: 400
            });
        }

        const id = env.CHAT_ROOMS.idFromName(room);
        const roomObject = env.CHAT_ROOMS.get(id);

        return roomObject.fetch(request);
    }
};

export class ChatRoom extends DurableObject {
    async fetch(request) {
        const url = new URL(request.url);
        const username = url.searchParams.get("username");

        if (
            !username ||
            username.length > 24 ||
            !/^[a-zA-Z0-9_-]+$/.test(username)
        ) {
            return new Response("Invalid username", {
                status: 400
            });
        }

        const pair = new WebSocketPair();
        const [client, server] = Object.values(pair);

      
        this.ctx.acceptWebSocket(server);

        // saving usernames
        server.serializeAttachment({ username });

        this.broadcast(`${username} joined the room!`);

        return new Response(null, {
            status: 101,
            webSocket: client
        });
    }

    webSocketMessage(ws, message) {
        const attachment = ws.deserializeAttachment();
        const username = attachment?.username || "Unknown";

        const text = typeof message === "string"
            ? message
            : new TextDecoder().decode(message);

        if (!text.trim()) return;
        if(text.trim()==="/who"){
            const members = this.getOnlineMembers();
            ws.send(`Online: (${members.length}): ${members.join(", ")}`)
            return
        }

        if (text.length > 2000) {
            ws.close(1009, "Message too large");
            return;
        }

        this.broadcast(`[${username}] ${text}`);
    }

    webSocketClose(ws, code, reason) {
        const attachment = ws.deserializeAttachment();
        const username = attachment?.username || "Unknown";

        this.broadcast(`${username} left the room!`);

        if (
            code >= 1000 &&
            code < 5000 &&
            ![1004, 1005, 1006, 1015].includes(code)
        ) {
            ws.close(code, reason);
        } else {
            ws.close();
        }
    }

    getOnlineMembers(){
        return this.ctx.getWebSockets().map(ws =>{
            const attachment = ws.deserializeAttachment();
            return attachment?.username || "Unknown";
        })
    }

    broadcast(message) {
        for (const ws of this.ctx.getWebSockets()) {
            try {
                ws.send(message);
            } catch (error) {
                
            }
        }
    }
}
