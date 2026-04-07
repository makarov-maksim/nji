import { useEffect, useState, useCallback } from 'react';
import { getAnalyticsOverview } from '../api';
import type { AnalyticsOverview } from '../api';

function formatDuration(seconds: number): string {
  if (!seconds || seconds === 0) return '0s';
  const m = Math.floor(seconds / 60);
  const s = Math.round(seconds % 60);
  if (m === 0) return `${s}s`;
  return `${m}m ${s}s`;
}

function formatPercent(value: number): string {
  if (value == null) return '0%';
  return `${(value * 100).toFixed(1)}%`;
}

export default function AnalyticsDashboard({ projectID }: { projectID: string }) {
  const [overview, setOverview] = useState<AnalyticsOverview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Filters
  const [dateFrom, setDateFrom] = useState('');
  const [dateTo, setDateTo] = useState('');
  const [appliedFrom, setAppliedFrom] = useState('');
  const [appliedTo, setAppliedTo] = useState('');

  const fetchOverview = useCallback(async (from: string, to: string) => {
    setLoading(true);
    setError('');
    try {
      const data = await getAnalyticsOverview(projectID, from || undefined, to || undefined);
      setOverview(data);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load analytics');
    } finally {
      setLoading(false);
    }
  }, [projectID]);

  useEffect(() => {
    fetchOverview(appliedFrom, appliedTo);
    const interval = setInterval(() => fetchOverview(appliedFrom, appliedTo), 30000);
    return () => clearInterval(interval);
  }, [projectID, appliedFrom, appliedTo, fetchOverview]);

  const handleApplyFilter = () => {
    setAppliedFrom(dateFrom);
    setAppliedTo(dateTo);
  };

  const cards = overview
    ? [
        {
          label: 'Total Sessions',
          value: String(overview.total_sessions ?? 0),
          color: 'text-gray-900',
        },
        {
          label: 'Total Pageviews',
          value: String(overview.total_pageviews ?? 0),
          color: 'text-gray-900',
        },
        {
          label: 'Avg Duration',
          value: formatDuration(overview.avg_duration_seconds ?? 0),
          color: 'text-gray-900',
        },
        {
          label: 'Avg Scroll Depth',
          value: formatPercent(overview.avg_scroll_depth ?? 0),
          color: 'text-gray-900',
        },
        {
          label: 'Bounce Rate',
          value: formatPercent(overview.bounce_rate ?? 0),
          color: (overview.bounce_rate ?? 0) > 0.5 ? 'text-red-600' : 'text-green-600',
        },
        {
          label: 'Conversion Rate',
          value: formatPercent(overview.conversion_rate ?? 0),
          color: (overview.conversion_rate ?? 0) > 0.03 ? 'text-green-600' : 'text-red-600',
        },
      ]
    : [];

  return (
    <div className="space-y-4">
      {/* Date filter */}
      <div className="bg-white rounded-xl border border-gray-200 p-5">
        <div className="flex flex-wrap items-end gap-3">
          <div>
            <label className="block text-xs font-medium text-gray-500 mb-1">From</label>
            <input
              type="date"
              value={dateFrom}
              onChange={(e) => setDateFrom(e.target.value)}
              className="px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-500 mb-1">To</label>
            <input
              type="date"
              value={dateTo}
              onChange={(e) => setDateTo(e.target.value)}
              className="px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <button
            onClick={handleApplyFilter}
            className="px-4 py-2 bg-blue-600 text-white text-sm rounded-lg hover:bg-blue-700 font-medium transition-colors"
          >
            Apply
          </button>
        </div>
      </div>

      {/* Content */}
      {loading ? (
        <div className="text-gray-500">Loading analytics...</div>
      ) : error ? (
        <div className="text-red-600">Error: {error}</div>
      ) : !overview ? (
        <div className="text-center py-12 bg-white rounded-xl border border-gray-200">
          <p className="text-gray-500">No analytics data available.</p>
          <p className="text-sm text-gray-400 mt-1">
            Integrate the analytics tracking script to start collecting data.
          </p>
        </div>
      ) : (
        <div className="bg-white rounded-xl border border-gray-200 p-5">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Overview</h2>
          <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
            {cards.map((card) => (
              <div key={card.label} className="bg-gray-50 rounded-lg p-4">
                <div className="text-xs font-medium text-gray-500 uppercase mb-1">{card.label}</div>
                <div className={`text-xl font-semibold ${card.color}`}>{card.value}</div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
