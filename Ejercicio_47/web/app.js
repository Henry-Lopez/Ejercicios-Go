const API_URL = 'http://localhost:8080/api';

// Elementos de la UI
const ui = {
    certHash: document.getElementById('cert-hash-output'),
    jwt: document.getElementById('jwt-output'),
    status: document.getElementById('status-message'),
    btnGetHash: document.getElementById('btn-get-hash'),
    btnIssueToken: document.getElementById('btn-issue-token'),
    // NUEVOS ELEMENTOS DE ENTRADA MANUAL
    manualJwtInput: document.getElementById('manual-jwt-input'),
    manualHashInput: document.getElementById('manual-hash-input'),
    btnManualVerify: document.getElementById('btn-manual-verify'),
    // Botones de prueba anterior (deshabilitados y simplificados)
    btnVerifySuccess: document.getElementById('btn-verify-success'),
    btnVerifyFail: document.getElementById('btn-verify-fail'),
    btnReset: document.getElementById('btn-reset')
};

// Variables de estado
let currentJWT = "";
let correctCertHash = "";

// Función de utilidad para llamadas AJAX
async function callAPI(endpoint, method = 'GET', body = null) {
    const options = {
        method: method,
        headers: { 'Content-Type': 'application/json' },
        body: body ? JSON.stringify(body) : null,
    };

    const response = await fetch(`${API_URL}/${endpoint}`, options);

    if (!response.ok) {
        let errorData;
        try {
            errorData = await response.json();
        } catch {
            errorData = { error: response.statusText || 'Error desconocido' };
        }
        throw new Error(errorData.error || `HTTP error! status: ${response.status}`);
    }

    return response.json();
}

// 1. Obtener Hash del Certificado
ui.btnGetHash.onclick = async () => {
    try {
        const data = await callAPI('client/hash', 'GET');
        correctCertHash = data.certHash;
        ui.certHash.value = correctCertHash;

        updateStatus("Hash de Certificado generado. Listo para emitir el Token.", 'status-success');
        ui.btnGetHash.disabled = true;
        ui.btnIssueToken.disabled = false;
    } catch (e) {
        updateStatus(`Error en Generación de Hash: ${e.message}`, 'status-error');
    }
};

// 2. Emitir Token Vinculado
ui.btnIssueToken.onclick = async () => {
    try {
        const certHash = ui.certHash.value;
        if (!certHash) return;

        const data = await callAPI('token/issue', 'POST', { certHash });
        currentJWT = data.jwt;
        ui.jwt.value = currentJWT;

        // Poner los valores en las casillas manuales
        ui.manualJwtInput.value = currentJWT;
        ui.manualHashInput.value = correctCertHash;

        updateStatus("JWT emitido con 'cnf.x5t#S256' vinculado al hash.", 'status-success');
        ui.btnIssueToken.disabled = true;
        ui.btnManualVerify.disabled = false;
    } catch (e) {
        updateStatus(`Error al emitir Token: ${e.message}`, 'status-error');
    }
};

// 3. NUEVA FUNCIÓN: Verificar Manualmente
ui.btnManualVerify.onclick = async () => {
    const jwtToVerify = ui.manualJwtInput.value.trim();
    const hashToVerify = ui.manualHashInput.value.trim();

    if (!jwtToVerify || !hashToVerify) {
        updateStatus("ERROR: JWT y Hash de Conexión no pueden estar vacíos.", 'status-error');
        return;
    }

    ui.btnManualVerify.disabled = true;
    updateStatus(`Verificando JWT: ${jwtToVerify.substring(0, 30)}... contra Hash: ${hashToVerify.substring(0, 10)}...`, 'status-initial');

    try {
        await callAPI('verify', 'POST', {
            jwt: jwtToVerify,
            currentCertHash: hashToVerify
        });

        // Verificación exitosa
        updateStatus(`✅ 200 OK: Acceso concedido. El hash ${hashToVerify.substring(0, 10)}... es válido.`, 'status-success');

    } catch (e) {
        // Verificación fallida (401)
        updateStatus(`❌ 401 UNAUTHORIZED: Rechazado. El Hash NO coincide o el JWT es inválido. Detalle: ${e.message}`, 'status-error');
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