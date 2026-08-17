function buildMatrix(rows, cols, source) {
  return Array.from({ length: rows }, (_, i) =>
    Array.from({ length: cols }, (_, j) => source?.[i]?.[j] ?? 0),
  );
}

export default function MatrixEditor({ matrix, onChange }) {
  const rows = matrix.length;
  const cols = matrix[0]?.length ?? 0;

  const resize = (nextRows, nextCols) => {
    onChange(buildMatrix(nextRows, nextCols, matrix));
  };

  const setValue = (i, j, value) => {
    const next = matrix.map((row) => [...row]);
    next[i][j] = Number(value);
    onChange(next);
  };

  return (
    <div className="matrix-editor">
      <div className="matrix-editor__controls">
        <label>
          Filas
          <input
            type="number"
            min={1}
            max={8}
            value={rows}
            onChange={(e) => resize(Number(e.target.value) || 1, cols)}
          />
        </label>
        <label>
          Columnas
          <input
            type="number"
            min={1}
            max={8}
            value={cols}
            onChange={(e) => resize(rows, Number(e.target.value) || 1)}
          />
        </label>
      </div>

      <div className="matrix-grid" style={{ gridTemplateColumns: `repeat(${cols}, 1fr)` }}>
        {matrix.map((row, i) =>
          row.map((value, j) => (
            <input
              key={`${i}-${j}`}
              type="number"
              value={value}
              onChange={(e) => setValue(i, j, e.target.value)}
            />
          )),
        )}
      </div>
    </div>
  );
}
