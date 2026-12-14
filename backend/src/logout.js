
import { hashToken } from "./auth.js";

export async function logout(request, env) {
    const authorization = request.headers.get("Authorization");

    if (!authorization?.startsWith("Bearer ")) {
        return Response.json(
            { error: "Not authenticated" },
            { status: 401 }
        );
    }

    const token = authorization.slice(7);

    if (!/^[a-f0-9]{64}$/.test(token)) {
        return Response.json(
            { error: "Invalid token" },
            { status: 401 }
        );
    }

    const tokenHash = await hashToken(token);

    await env.linetty_db
        .prepare("DELETE FROM sessions WHERE token_hash = ?")
        .bind(tokenHash)
        .run();

    return Response.json({ message: "Logged out successfully" });
}
