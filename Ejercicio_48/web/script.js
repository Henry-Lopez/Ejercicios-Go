const form = document.getElementById("auditForm");
const msg = document.getElementById("msg");
const tbody = document.getElementById("logsBody");

// 🔹 Enviar nuevo log
form.addEventListener("submit", async (e) => {
    e.preventDefault();

    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());

    const res = await fetch("/api/audit", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
    });

    const result = await res.json();
    msg.innerHTML =
        result.status === "registrado"
            ? "<span class='ok'>✅ Log registrado correctamente</span>"
            : "<span class='error'>❌ Error: " + result.error + "</span>";

    form.reset();
    await cargarLogs();
});

// 🔹 Cargar logs desde el backend
async function cargarLogs() {
    const res = await fetch("/api/logs");
    const logs = await res.json();
    tbody.innerHTML = "";

    if (!logs.length) {
        tbody.innerHTML = `<tr><td colspan="7" style="text-align:center;">Sin registros</td></tr>`;
        return;
    }

    logs.reverse().forEach((log) => {
        const tr = document.createElement("tr");
        tr.innerHTML = `
      <td>${log.timestamp || log.time || "-"}</td>
      <td>${log.jti || "-"}</td>
      <td>${log.sub || "-"}</td>
      <td>${log.iss || "-"}</td>
      <td>${log.aud || "-"}</td>
      <td class="${log.resultado?.toLowerCase() === "éxito" ? "success" : "fail"}">
        ${log.resultado || "-"}
      </td>
      <td>${log.causa || "-"}</td>
    `;
        tbody.appendChild(tr);
    });
}

// Cargar logs al iniciar
cargarLogs();
setInterval(cargarLogs, 5000); // actualiza cada 5s
