import { useState } from "react";
import { useAuth } from "../hooks/useAuth";

export default function Login() {
    const { handleLogin, loading, error } = useAuth();
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");

    const onSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        try {
            await handleLogin(email, password);
            window.location.href = "/dashboard";
        } catch {
            // error manejado por hook
        }
    };

    return (
        <div className="min-h-screen flex items-center justify-center bg-[#0b132b]">
            <div className="bg-[#1c2541] shadow-lg rounded-2xl p-8 w-full max-w-md text-gray-100">
                <h1 className="text-3xl font-bold text-center mb-2">Mini-IdP</h1>
                <p className="text-center text-gray-400 mb-8">Inicia sesión para acceder a tu panel</p>

                <form onSubmit={onSubmit} className="space-y-4">
                    <div>
                        <label className="block text-sm font-semibold mb-1">Nombre de Usuario</label>
                        <div className="relative">
                            <input
                                type="email"
                                placeholder="ej. usuario@dominio.com"
                                value={email}
                                onChange={(e) => setEmail(e.target.value)}
                                className="w-full rounded-md bg-[#0b132b] border border-gray-600 px-4 py-2 pl-10 focus:ring-2 focus:ring-indigo-500 focus:outline-none"
                            />
                            <span className="absolute left-3 top-2.5 text-gray-400">👤</span>
                        </div>
                    </div>

                    <div>
                        <label className="block text-sm font-semibold mb-1">Contraseña</label>
                        <div className="relative">
                            <input
                                type="password"
                                placeholder="Ingresa tu contraseña"
                                value={password}
                                onChange={(e) => setPassword(e.target.value)}
                                className="w-full rounded-md bg-[#0b132b] border border-gray-600 px-4 py-2 pl-10 focus:ring-2 focus:ring-indigo-500 focus:outline-none"
                            />
                            <span className="absolute left-3 top-2.5 text-gray-400">🔒</span>
                        </div>
                    </div>

                    <button
                        type="submit"
                        disabled={loading}
                        className="w-full mt-6 bg-[#0b132b] hover:bg-[#111b3c] text-white font-semibold py-2 rounded-md transition duration-200"
                    >
                        {loading ? "Ingresando..." : "Ingresar"}
                    </button>

                    {error && <p className="text-red-400 text-center mt-2">{error}</p>}
                </form>

                <p className="text-center text-sm text-gray-500 mt-6 cursor-pointer hover:text-gray-300">
                    ¿Olvidaste tu contraseña?
                </p>
            </div>
        </div>
    );
}
