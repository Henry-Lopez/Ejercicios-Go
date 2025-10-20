import { useAuth } from "../hooks/useAuth";

export default function Dashboard() {
    const { user, logout } = useAuth();

    if (!user) {
        return (
            <div className="min-h-screen flex items-center justify-center bg-[#0b132b] text-gray-100">
                <div className="text-center">
                    <p className="text-lg">Cargando usuario...</p>
                </div>
            </div>
        );
    }

    return (
        <div className="min-h-screen bg-[#0b132b] text-gray-100 flex flex-col items-center justify-center">
            <div className="bg-[#1c2541] p-8 rounded-2xl shadow-lg w-full max-w-lg text-center">
                <h1 className="text-3xl font-bold mb-4">Bienvenido al Panel</h1>
                <p className="text-gray-400 mb-2">Sesión iniciada como:</p>
                <p className="text-xl font-semibold">{user.name}</p>
                <p className="text-gray-400 mb-8">{user.email}</p>
                <button
                    onClick={logout}
                    className="px-6 py-2 bg-red-600 hover:bg-red-700 rounded-md font-semibold transition-colors"
                >
                    Cerrar Sesión
                </button>
            </div>
        </div>
    );
}
