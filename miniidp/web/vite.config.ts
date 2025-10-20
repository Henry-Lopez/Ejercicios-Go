import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
    plugins: [react()],
    server: {
        port: 5173,
        proxy: {
            // opcional: si tu backend estuviera detrás de /api
            // "/api": "http://localhost:8080",
        },
    },
});
