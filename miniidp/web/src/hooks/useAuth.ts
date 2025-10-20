import { useCallback, useEffect, useState } from "react";
import { login, refresh, LoginResponse } from "../api/auth";

type AuthUser = LoginResponse["user"] | null;

export function useAuth() {
    const [user, setUser] = useState<AuthUser>(null);
    const [accessToken, setAccessToken] = useState<string | null>(null);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        const stored = localStorage.getItem("access_token");
        if (stored) {
            setAccessToken(stored);
            fetchMe(stored);
        }
    }, []);

    const fetchMe = useCallback(async (token: string) => {
        try {
            const res = await fetch("http://localhost:8080/me", {
                headers: { Authorization: `Bearer ${token}` },
            });
            if (res.ok) {
                const data = await res.json();
                setUser(data);
                localStorage.setItem("user", JSON.stringify(data));
            } else {
                console.warn("Token inválido o expirado");
                logout();
            }
        } catch (e) {
            console.error("Error al obtener usuario:", e);
            logout();
        }
    }, []);

    const handleLogin = useCallback(async (email: string, password: string) => {
        setLoading(true);
        setError(null);
        try {
            const res = await login(email, password);
            setUser(res.user ?? null);
            setAccessToken(res.access_token);
            localStorage.setItem("access_token", res.access_token);
            await fetchMe(res.access_token);
        } catch (e: any) {
            setError(e?.message ?? "Error de autenticación");
            throw e;
        } finally {
            setLoading(false);
        }
    }, [fetchMe]);

    const handleRefresh = useCallback(async () => {
        try {
            const res = await refresh();
            setAccessToken(res.access_token);
            localStorage.setItem("access_token", res.access_token);
        } catch (e) {
            console.error("Error al refrescar token", e);
        }
    }, []);

    const logout = useCallback(() => {
        setUser(null);
        setAccessToken(null);
        localStorage.removeItem("access_token");
        localStorage.removeItem("user");
        window.location.href = "/";
    }, []);

    return { user, accessToken, loading, error, handleLogin, handleRefresh, logout };
}
