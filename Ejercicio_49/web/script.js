const ta = document.getElementById("input");
const btn = document.getElementById("btnValidate");
const btnClear = document.getElementById("btnClear");
const res = document.getElementById("result");

const chkUncontrolled = document.getElementById("triggerUncontrolled");
const chkIndex = document.getElementById("triggerIndex");

btn.addEventListener("click", async () => {
    let text = ta.value.trim();
    let payload;

    if (!text) {
        payload = {
            jti: "test-jti",
            sub: "test-user",
            iss: "auth.local",
            aud: "web-client",
            resultado: "éxito",
            causa: "ok"
        };
    } else {
        try {
            payload = JSON.parse(text);
        } catch (e) {
            // si no es JSON, lo enviamos tal cual (servidor devolverá bad format)
            payload = text;
        }
    }

    // agregar triggers si están marcados
    if (typeof payload === "object" && payload !== null) {
        if (chkUncontrolled.checked) {
            payload.trigger_uncontrolled = true;
        }
        if (chkIndex.checked) {
            payload.trigger_index = true;
        }
    } else {
        // si payload no es objeto JSON, reemplazamos por triggers
        payload = {};
        if (chkUncontrolled.checked) payload.trigger_uncontrolled = true;
        if (chkIndex.checked) payload.trigger_index = true;
    }

    res.textContent = "Enviando...";

    try {
        const r = await fetch("/api/validate", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload),
        });

        // Si el servidor murió por panic, fetch fallará y caerá en el catch.
        const j = await r.json();
        if (j.ok) {
            res.innerHTML = `<div class="ok">VALID: ✅</div><pre>${JSON.stringify(j.token || j, null, 2)}</pre>`;
        } else {
            res.innerHTML = `<div class="err">INVALID / ERROR: ${j.error || JSON.stringify(j)}</div>` +
                (j.token ? `<pre>${JSON.stringify(j.token, null, 2)}</pre>` : "");
        }
    } catch (err) {
        // Aquí es donde cae si el servidor murió (panic no controlado)
        res.innerHTML = `<div class="err">ERROR: ${err.message} — el servidor pudo haber caído por panic (revisá la terminal).</div>`;
    }
});

btnClear.addEventListener("click", () => {
    ta.value = "";
    res.textContent = "Esperando validación...";
    chkUncontrolled.checked = false;
    chkIndex.checked = false;
});
