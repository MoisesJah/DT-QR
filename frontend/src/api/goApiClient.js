const BASE_URL = import.meta.env.VITE_GO_API_URL ?? 'http://localhost:8080';

export async function requestToken(clientId, clientSecret) {
  const response = await fetch(`${BASE_URL}/api/v1/auth/token`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ clientId, clientSecret }),
  });

  if (!response.ok) {
    throw new Error('Credenciales inválidas');
  }

  const data = await response.json();
  return data.token;
}

export async function decomposeMatrix(token, matrix) {
  const response = await fetch(`${BASE_URL}/api/v1/qr`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({ matrix }),
  });

  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    throw new Error(body.message ?? 'No se pudo calcular la factorización QR');
  }

  return response.json();
}
