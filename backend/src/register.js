
import { hashPassword } from "./auth.js";

export async function register(request, env) {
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
        !/^[a-zA-Z0-9_-]{3,24}$/.test(username)
    ) {
        return Response.json(
            { error: "Username must be 3-24 characters and contain only letters, numbers, _ or -" },
            { status: 400 }
        );
    }

    if (
        typeof password !== "string" ||
        password.length < 8 ||
        password.length > 128
    ) {
        return Response.json(
            { error: "Password must be between 8 and 128 characters" },
            { status: 400 }
        );
    }

    const existingUser = await env.linetty_db
        .prepare("SELECT id FROM users WHERE username = ?")
        .bind(username)
        .first();

    if (existingUser) {
        return Response.json(
            { error: "Username already exists" },
            { status: 409 }
        );
    }

    const userId = crypto.randomUUID();
    const passwordHash = await hashPassword(password);
    const createdAt = Math.floor(Date.now() / 1000);

    try {
        await env.linetty_db
            .prepare(
                "INSERT INTO users (id, username, password_hash, created_at) VALUES (?, ?, ?, ?)"
            )
            .bind(userId, username, passwordHash, createdAt)
            .run();
    } catch (error) {
        return Response.json(
            { error: "Could not create account" },
            { status: 500 }
        );
    }

    return Response.json(
        {
            message: "Account created successfully",
            user: {
                id: userId,
                username
            }
        },
        { status: 201 }
    );
}
