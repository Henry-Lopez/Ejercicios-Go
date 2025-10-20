export interface LoginResponse {
    access_token: string;
    refresh_token?: string;
    user?: {
        id?: string;
        email?: string;
        name?: string;
        role?: string;
    };
}


export async function login(email: string, password: string): Promise<LoginResponse> {
    const res = await fetch("http://localhost:8080/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password }), // ✅ era "username"
        credentials: "include",
    });

    if (!res.ok) throw new Error("Credenciales inválidas");
    return res.json();
}

export async function refresh(): Promise<LoginResponse> {
    const res = await fetch("http://localhost:8080/refresh", {
        method: "POST",
        credentials: "include",
    });
    if (!res.ok) throw new Error("Error al refrescar token");
    return res.json();
}
