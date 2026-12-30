const WIDTH = 1000;

// Turns readings into SVG paths. Missing data breaks the line instead of
// drawing a straight one across the gap. Lines that share a chart pass the same
// extent, so they share a scale.
export const plot = ({ points, metric, start, end, step, height, convert = (v) => v, fromZero = false, extent = null }) => {
    const values = points
        .filter((p) => p[metric] != null)
        .map((p) => ({ time: p.time, value: convert(p[metric]) }));
    if (!values.length) return { points: [], segments: [], low: 0, high: 1 };

    let low = Math.min(...(extent ?? values.map((p) => p.value)));
    let high = Math.max(...(extent ?? values.map((p) => p.value)));
    const pad = Math.max((high - low) * 0.08, 0.5);
    low = fromZero ? 0 : low - pad;
    high += pad;

    const placed = values.map((p) => ({
        ...p,
        x: Math.min(WIDTH, Math.max(0, ((p.time - start) / (end - start)) * WIDTH)),
        y: height - ((p.value - low) / (high - low)) * height,
    }));

    const groups = [];
    placed.forEach((p, i) => {
        if (i === 0 || p.time - placed[i - 1].time > step * 2.5) groups.push([]);
        groups[groups.length - 1].push(p);
    });
    const segments = groups.map((group) => {
        const line = `M${group.map((p) => `${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join('L')}`;
        return { line, area: `${line}L${group[group.length - 1].x.toFixed(1)} ${height}L${group[0].x.toFixed(1)} ${height}Z` };
    });
    return { points: placed, segments, low, high };
};
