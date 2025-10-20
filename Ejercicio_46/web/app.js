const API_URL = 'http://localhost:8080/api';

// Elementos de la UI
const ui = {
    jkt: document.getElementById('jkt-output'),
    jwt: document.getElementById('jwt-output'),
    challenge: document.getElementById('challenge-output'),
    signature: document.getElementById('signature-output'),
    status: document.getElementById('status-message'),
    btnInitKeys: document.getElementById('btn-init-keys'),
    btnIssueToken: document.getElementById('btn-issue-token'),
    // Botones automáticos (originales)
    btnVerify: document.getElementById('btn-verify'),
    btnVerifyInvalidSignature: document.getElementById('btn-verify-invalid-sig'),
    btnVerifyWrongChallenge: document.getElementById('btn-verify-wrong-challenge'),
    btnVerifyTamperedJWT: document.getElementById('btn-verify-tampered-jwt'),
    // NUEVOS ELEMENTOS DE ENTRADA MANUAL
    manualJwtInput: document.getElementById('manual-jwt-input'),
    manualChallengeInput: document.getElementById('manual-challenge-input'),
    manualSignatureInput: document.getElementById('manual-signature-input'),
    btnManualVerify: document.getElementById('btn-manual-verify'),
    btnReset: document.getElementById('btn-reset')
};

// Variables de estado
let currentJWT = "";
let currentChallenge = "";
let currentSignature = "";

// Función de utilidad para llamadas AJAX
async function callAPI(endpoint, method = 'GET', body = null) {
    const options = {
        method: method,
        headers: { 'Content-Type': 'application/json' },
        body: body ? JSON.stringify(body) : null,
    };

    const response = await fetch(`${API_URL}/${endpoint}`, options);

    const data = await response.json();
    if (!response.ok) {
        throw new Error(data.error || `HTTP error! status: ${response.status}`);
    }
    return data;
}

// 1. Inicializar Claves y JKT
ui.btnInitKeys.onclick = async () => {
    try {
        updateStatus("⏳ Generando claves RSA y calculando JKT...", 'status-initial');
        const data = await callAPI('client/init', 'POST');
        ui.jkt.value = data.jkt;

        updateStatus("✅ Claves generadas con éxito. Listo para obtener el Token.", 'status-success');
        ui.btnInitKeys.disabled = true;
        ui.btnIssueToken.disabled = false;
    } catch (e) {
        updateStatus(`❌ Error en Generación de Claves: ${e.message}`, 'status-error');
        ui.btnInitKeys.disabled = false;
    }
};

// 2. Obtener Token, Reto y Firma (Flujo completo de emisión)
ui.btnIssueToken.onclick = async () => {
    try {
        const jkt = ui.jkt.value;
        if (!jkt) return;

        updateStatus("⏳ Solicitando JWT, Reto y Firmando (simulación cliente)...", 'status-initial');

        // A) Obtener JWT
        const tokenData = await callAPI('token/issue', 'POST', { jkt });
        currentJWT = tokenData.jwt;
        ui.jwt.value = currentJWT;

        // B) Obtener Challenge
        const challengeData = await callAPI('challenge', 'GET');
        currentChallenge = challengeData.challenge;
        ui.challenge.value = currentChallenge;

        // C) Cliente firma el Reto
        const signData = await callAPI('client/sign', 'POST', { challenge: currentChallenge });
        currentSignature = signData.signature;
        ui.signature.value = currentSignature;

        // Copiar valores a las casillas manuales
        ui.manualJwtInput.value = currentJWT;
        ui.manualChallengeInput.value = currentChallenge;
        ui.manualSignatureInput.value = currentSignature;

        updateStatus("✅ Flujo de Emisión Completo. Botones y Campos listos para verificación.", 'status-success');
        ui.btnIssueToken.disabled = true;
        // Habilitar TODOS los botones y el botón manual
        ui.btnVerify.disabled = false;
        ui.btnVerifyInvalidSignature.disabled = false;
        ui.btnVerifyWrongChallenge.disabled = false;
        ui.btnVerifyTamperedJWT.disabled = false;
        ui.btnManualVerify.disabled = false;
    } catch (e) {
        updateStatus(`❌ Error al Obtener/Firmar: ${e.message}`, 'status-error');
        ui.btnIssueToken.disabled = false;
    }
};


// 3. Obtener Reto, Firmar y Verificar PoP (CASO EXITOSO AUTOMÁTICO)
ui.btnVerify.onclick = async () => {
    await verifyPoP(false, false, false);
};

// 4. TEST: Firma Inválida (401 AUTOMÁTICO)
ui.btnVerifyInvalidSignature.onclick = async () => {
    await verifyPoP(true, false, false);
};

// 5. TEST: Challenge Diferente (401 AUTOMÁTICO)
ui.btnVerifyWrongChallenge.onclick = async () => {
    await verifyPoP(false, true, false);
};

// 6. TEST: JWT Manipulado (401 AUTOMÁTICO)
ui.btnVerifyTamperedJWT.onclick = async () => {
    await verifyPoP(false, false, true);
};

// Función principal de verificación con opciones de ataque (Mantiene la lógica original)
async function verifyPoP(corruptSignature = false, wrongChallenge = false, tamperJWT = false) {
    // Si usas los botones automáticos, ya tienes los valores generados en currentJWT, currentChallenge, currentSignature
    // Esta función mantiene la lógica de ataque simulada del código original
    try {
        // PREPARAR DATOS
        let jwtToSend = currentJWT;
        let challengeToSend = currentChallenge;
        let signatureToSend = currentSignature;

        // 🔴 ATAQUES SIMULADOS
        if (corruptSignature) {
            updateStatus("🚨 ATACANTE: Modificando la firma...", 'status-initial');
            signatureToSend = 'X' + currentSignature.substring(1);
        }

        if (wrongChallenge) {
            updateStatus("🚨 ATACANTE: Usando un challenge diferente...", 'status-initial');
            // Generar un reto falso, ya que el servidor NO tiene que verificar el reto en sí,
            // sino que el reto *firmado* coincide con el JWT. Pero este ataque es válido
            // si el backend verifica que el challenge existe o es reciente.
            challengeToSend = "FAKE_CHALLENGE_" + Math.random().toString(36).substring(7);
        }

        if (tamperJWT) {
            updateStatus("🚨 ATACANTE: Manipulando el JWT...", 'status-initial');
            jwtToSend = currentJWT + "TAMPERED";
        }

        // C) Servidor verifica el Token y el PoP
        updateStatus("⏳ Enviando al servidor para verificación (JWT + PoP)...", 'status-initial');
        await callAPI('verify', 'POST', {
            jwt: jwtToSend,
            challenge: challengeToSend,
            signature: signatureToSend
        });

        // D) Resultado exitoso
        updateStatus("✅ 200 OK: Acceso concedido. Proof-of-Possession válida.", 'status-success');

    } catch (e) {
        // D) Resultado fallido
        if (corruptSignature) {
            updateStatus("❌ 401 UNAUTHORIZED: Firma corrupta detectada. El servidor rechazó la petición.", 'status-error');
        } else if (wrongChallenge) {
            updateStatus("❌ 401 UNAUTHORIZED: Challenge incorrecto o JWT inválido. El servidor rechazó la petición.", 'status-error');
        } else if (tamperJWT) {
            updateStatus("❌ 401 UNAUTHORIZED: JWT manipulado detectado. El servidor rechazó la petición.", 'status-error');
        } else {
            updateStatus("❌ 401 UNAUTHORIZED: Prueba de Posesión Fallida. El servidor rechazó la petición.", 'status-error');
        }
    }
}


// 7. NUEVA FUNCIÓN: Verificar PoP Manualmente
ui.btnManualVerify.onclick = async () => {
    const jwtToVerify = ui.manualJwtInput.value.trim();
    const challengeToVerify = ui.manualChallengeInput.value.trim();
    const signatureToVerify = ui.manualSignatureInput.value.trim();

    if (!jwtToVerify || !challengeToVerify || !signatureToVerify) {
        updateStatus("ERROR: Todos los campos de verificación deben estar llenos.", 'status-error');
        return;
    }

    ui.btnManualVerify.disabled = true;
    updateStatus("⏳ Enviando datos manuales al servidor para verificación...", 'status-initial');

    try {
        // Llamada a la API de verificación con los datos manuales
        await callAPI('verify', 'POST', {
            jwt: jwtToVerify,
            challenge: challengeToVerify,
            signature: signatureToVerify
        });

        // Resultado exitoso
        updateStatus("✅ 200 OK: Acceso concedido. Prueba de Posesión (PoP) manual válida.", 'status-success');

    } catch (e) {
        // Resultado fallido (401)
        updateStatus(`❌ 401 UNAUTHORIZED: Rechazado. La Prueba de Posesión manual falló. Detalle: ${e.message}`, 'status-error');
    } finally {
        ui.btnManualVerify.disabled = false;
    }
};


// Reiniciar
ui.btnReset.onclick = () => {
    window.location.reload();
};

// Utilidad para actualizar el estado
function updateStatus(message, className) {
    ui.status.textContent = message;
    ui.status.className = '';
    ui.status.classList.add(className);
}