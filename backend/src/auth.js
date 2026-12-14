const encoder =  new TextEncoder();

function toHex(buffer){
    return Array.from(new Uint8Array(buffer))
            .map(byte => byte.toString(16).padStart(2,"0"))
            .join("");
}



export async function hashPassword(password) {
    const salt = crypto.getRandomValues(new Uint8Array(16));

    const key = await crypto.subtle.importKey(
        "raw",
        encoder.encode(password),
        "PBKDF2",
        false,
        ["deriveBits"]
    );

    const derived = await crypto.subtle.deriveBits(
        {
            name: "PBKDF2",
            salt,
            iterations: 600000,
            hash: "SHA-256"
        },
        key,
        256
    );

    return `pbkdf2-sha256$600000$${toHex(salt)}$${toHex(derived)}`;
}

export async function verifyPassword(password, storedHash) {
    const parts = storedHash.split("$");

    if (parts.length !== 4 || parts[0] !== "pbkdf2-sha256") {
        return false;
    }

    const iterations = Number(parts[1]);

    if (!Number.isInteger(iterations) || iterations !== 600000) {
        return false;
    }

    const saltHex = parts[2];
    const expectedHex = parts[3];

    if (
        !/^[a-f0-9]{32}$/i.test(saltHex) ||
        !/^[a-f0-9]{64}$/i.test(expectedHex)
    ) {
        return false;
    }

    const salt = new Uint8Array(
        saltHex.match(/.{2}/g).map(byte => parseInt(byte, 16))
    );

    const key = await crypto.subtle.importKey(
        "raw",
        encoder.encode(password),
        "PBKDF2",
        false,
        ["deriveBits"]
    );

    const derived = await crypto.subtle.deriveBits(
        {
            name: "PBKDF2",
            salt,
            iterations,
            hash: "SHA-256"
        },
        key,
        256
    );

    const actualHex = toHex(derived);

    return actualHex === expectedHex;
}


export async function createSessionToken() {
    const bytes = crypto.getRandomValues(new Uint8Array(32));

    return Array.from(bytes)
        .map(byte => byte.toString(16).padStart(2, "0"))
        .join("");
}

export async function hashToken(token) {
    const data = new TextEncoder().encode(token);
    const hash = await crypto.subtle.digest("SHA-256", data);

    return toHex(hash);
}


export async function authenticate(request, env) {
    const authorization = request.headers.get("Authorization");

    if (!authorization?.startsWith("Bearer ")) {
        return null;
    }

    const token = authorization.slice(7);

    if (!/^[a-f0-9]{64}$/.test(token)) {
        return null;
    }

    const tokenHash = await hashToken(token);
    const now = Math.floor(Date.now() / 1000);

    const session = await env.linetty_db
        .prepare(`
            SELECT users.id, users.username
            FROM sessions
            JOIN users ON users.id = sessions.user_id
            WHERE sessions.token_hash = ?
            AND sessions.expires_at > ?
        `)
        .bind(tokenHash, now)
        .first();

    return session || null;
}
