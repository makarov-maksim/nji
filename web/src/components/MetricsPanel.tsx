import { useEffect, useState } from 'react';
import { getMetrics } from '../api';
import type { Metrics } from '../api';

function formatBytes(bytes: number) {
  if (!bytes || bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}

export default function MetricsPanel({ projectID }: { projectID: string }) {
  const [metrics, setMetrics] = useState<Metrics | null>(null);
  const [error, setError] = useState(false);

  const fetchMetrics = async () => {
    try {
      const resp = await getMetrics(projectID);
      setMetrics(resp.metrics ?? null);
      setError(false);
    } catch {
      setError(true);
    }
  };

  useEffect(() => {
    fetchMetrics();
    const interval = setInterval(fetchMetrics, 10000);
    return () => clearInterval(interval);
  }, [projectID]);

  if (error || !metrics) {
    return (
      <div className="bg-white rounded-xl border border-gray-200 p-5">
        <h2 className="text-lg font-semibold text-gray-900 mb-4">Metrics</h2>
        <p className="text-sm text-gray-500">
          {error ? 'Unable to load metrics' : 'Loading metrics...'}
        </p>
      </div>
    );
  }

  const cards = [
    {
      label: 'CPU',
      value: `${(metrics.cpu_percent ?? 0).toFixed(1)}%`,
    },
    {
      label: 'Memory',
      value: `${formatBytes(metrics.memory_usage ?? 0)} / ${formatBytes(metrics.memory_limit ?? 0)}`,
    },
    {
      label: 'Network RX',
      value: formatBytes(metrics.network_rx ?? 0),
    },
    {
      label: 'Network TX',
      value: formatBytes(metrics.network_tx ?? 0),
    },
  ];

  return (
    <div className="bg-white rounded-xl border border-gray-200 p-5">
      <h2 className="text-lg font-semibold text-gray-900 mb-4">Metrics</h2>
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        {cards.map((card) => (
          <div key={card.label} className="bg-gray-50 rounded-lg p-4">
            <div className="text-xs font-medium text-gray-500 uppercase mb-1">{card.label}</div>
            <div className="text-lg font-semibold text-gray-900">{card.value}</div>
          </div>
        ))}
      </div>
    </div>
  );
}
