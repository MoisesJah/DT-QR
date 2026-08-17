function formatNumber(value) {
  return Number(value.toFixed(4));
}

export default function StatisticsPanel({ statistics }) {
  return (
    <div className="statistics-panel">
      <h3>Estadísticas</h3>
      <dl>
        <dt>Máximo</dt>
        <dd>{formatNumber(statistics.max)}</dd>
        <dt>Mínimo</dt>
        <dd>{formatNumber(statistics.min)}</dd>
        <dt>Promedio</dt>
        <dd>{formatNumber(statistics.average)}</dd>
        <dt>Suma total</dt>
        <dd>{formatNumber(statistics.sum)}</dd>
        <dt>¿Alguna matriz diagonal?</dt>
        <dd>{statistics.anyDiagonal ? 'Sí' : 'No'}</dd>
      </dl>
      <ul className="diagonal-list">
        {statistics.diagonal.map((entry) => (
          <li key={entry.name}>
            {entry.name.toUpperCase()}: {entry.isDiagonal ? 'diagonal' : 'no diagonal'}
          </li>
        ))}
      </ul>
    </div>
  );
}
