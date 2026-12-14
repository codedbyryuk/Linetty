
import { authenticate } from "./auth.js";

export async function profile(request, env) {
    const user = await authenticate(request, env);

    if (!user) {
        return Response.json(
            { error: "Invalid or expired session" },
            { status: 401 }
        );
    }

    return Response.json({
        user: {
            id: user.id,
            username: user.username
        }
    });
}
