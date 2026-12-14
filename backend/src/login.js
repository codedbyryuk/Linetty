
import {
    verifyPassword,
    createSessionToken,
    hashToken
} from "./auth.js";

export async function login(request, env) {
    let body;

    try {
        body = await request.json();
    } catch {
        return Response.json(
            { error: "Invalid JSON body" },
            { status: 400 }
        );
    }

    const { username, password } = body;

    if (
        typeof username !== "string" ||
        typeof password !== "string"
    ) {
        return Response.json(
            { error: "Username and password are required" },
            { status: 400 }
        );
    }

    const user = await env.linetty_db
        .prepare(
            "SELECT id, username, password_hash FROM users WHERE username = ?"
        )
        .bind(username)
        .first();

    if (!user) {
        return Response.json(
            { error: "Invalid username or password" },
            { status: 401 }
        );
    }

    const validPassword = await verifyPassword(
        password,
        user.password_hash
    );

    if (!validPassword) {
        return Response.json(
            { error: "Invalid username or password" },
            { status: 401 }
        );
    }

    const token = await createSessionToken();
    const tokenHash = await hashToken(token);

    const sessionId = crypto.randomUUID();
    const createdAt = Math.floor(Date.now() / 1000);
    const expiresAt = createdAt + (7 * 24 * 60 * 60);

    await env.linetty_db
        .prepare(
            `INSERT INTO sessions
            (id, user_id, token_hash, expires_at, created_at)
            VALUES (?, ?, ?, ?, ?)`
        )
        .bind(
            sessionId,
            user.id,
            tokenHash,
            expiresAt,
            createdAt
        )
        .run();

    return Response.json({
        message: "Login successful",
        token,
        expiresAt,
        user: {
            id: user.id,
            username: user.username
        }
    });
}
