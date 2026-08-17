import { useState } from 'react';
import MatrixEditor from './components/MatrixEditor.jsx';
import MatrixTable from './components/MatrixTable.jsx';
import StatisticsPanel from './components/StatisticsPanel.jsx';
import { requestToken, decomposeMatrix } from './api/goApiClient.js';

const INITIAL_MATRIX = [
  [12, -51, 4],
  [6, 167, -68],
  [-4, 24, -41],
];

export default function App() {
  const [token, setToken] = useState(null);
  const [credentials, setCredentials] = useState({ clientId: 'demo-client', clientSecret: 'demo-secret' });
  const [matrix, setMatrix] = useState(INITIAL_MATRIX);
  const [result, setResult] = useState(null);
  const [error, setError] = useState(null);
  const [loading, setLoading] = useState(false);

  const handleLogin = async (event) => {
    event.preventDefault();
    setError(null);
    try {
      const issuedToken = await requestToken(credentials.clientId, credentials.clientSecret);
      setToken(issuedToken);
    } catch (err) {
      setError(err.message);
    }
  };

  const handleDecompose = async () => {
    setError(null);
    setLoading(true);
    try {
      const response = await decomposeMatrix(token, matrix);
      setResult(response);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="app">
      <h1>Factorización QR + Estadísticas</h1>

      {!token ? (
        <form className="login-form" onSubmit={handleLogin}>
          <label>
            Client ID
            <input
              value={credentials.clientId}
              onChange={(e) => setCredentials({ ...credentials, clientId: e.target.value })}
            />
          </label>
          <label>
            Client Secret
            <input
              type="password"
              value={credentials.clientSecret}
              onChange={(e) => setCredentials({ ...credentials, clientSecret: e.target.value })}
            />
          </label>
          <button type="submit">Obtener token</button>
        </form>
      ) : (
        <section>
          <MatrixEditor matrix={matrix} onChange={setMatrix} />
          <button onClick={handleDecompose} disabled={loading}>
            {loading ? 'Calculando…' : 'Calcular QR'}
          </button>
        </section>
      )}

      {error && <p className="error">{error}</p>}

      {result && (
        <section className="results">
          <MatrixTable title="Q" matrix={result.q} />
          <MatrixTable title="R" matrix={result.r} />
          <StatisticsPanel statistics={result.statistics} />
        </section>
      )}
    </main>
  );
}
