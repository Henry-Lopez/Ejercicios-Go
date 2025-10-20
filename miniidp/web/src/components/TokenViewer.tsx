import React from "react";

export default function TokenViewer({ token }: { token: string }) {
    if (!token) return <p>No token</p>;

    const parts = token.split(".");
    let payload: any = {};
    try {
        payload = JSON.parse(atob(parts[1]));
    } catch {
        payload = { error: "invalid token" };
    }

    return (
        <pre
            style={{
                background: "#111",
                color: "#0f0",
                padding: "1em",
                borderRadius: 8,
                overflowX: "auto",
            }}
        >
      {JSON.stringify(payload, null, 2)}
    </pre>
    );
}
