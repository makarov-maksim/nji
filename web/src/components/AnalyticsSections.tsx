import { useEffect, useState, useCallback } from 'react';
import { getAnalyticsSections } from '../api';
import type { SectionAnalytics } from '../api';

function formatDuration(seconds: number): string {
  if (!seconds || seconds === 0) return '0s';
  const m = Math.floor(seconds / 60);
  const s = Math.round(seconds % 60);
  if (m === 0) return `${s}s`;
  return `${m}m ${s}s`;
}

export default function AnalyticsSections({ projectID }: { projectID: string }) {
  const [sections, setSections] = useState<SectionAnalytics[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Filters
  const [dateFrom, setDateFrom] = useState('');
  const [dateTo, setDateTo] = useState('');
  const [appliedFrom, setAppliedFrom] = useState('');
  const [appliedTo, setAppliedTo] = useState('');

  const fetchSections = useCallback(async (from: string, to: string) => {
    setLoading(true);
    setError('');
    try {
      const data = await getAnalyticsSections(projectID, from || undefined, to || undefined);
      const items = Array.isArray(data) ? data : [];
      // Sort by view_rate descending
      items.sort((a, b) => (b.view_rate ?? 0) - (a.view_rate ?? 0));
      setSections(items);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load sections');
    } finally {
      setLoading(false);
    }
  }, [projectID]);

  useEffect(() => {
    fetchSections(appliedFrom, appliedTo);
  }, [projectID, appliedFrom, appliedTo, fetchSections]);

  const handleApplyFilter = () => {
    setAppliedFrom(dateFrom);
    setAppliedTo(dateTo);
  };

  // Detect drop-off points: sections where the view rate drops significantly from the previous one
  const getDropOffClass = (index: number): string => {
    if (index === 0) return '';
    const prev = sections[index - 1]?.view_rate ?? 0;
    const curr = sections[index]?.view_rate ?? 0;
    if (prev > 0 && curr / prev < 0.5) return 'border-l-4 border-red-400';
    if (prev > 0 && curr / prev < 0.75) return 'border-l-4 border-yellow-400';
    return '';
  };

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
        <div className="text-gray-500">Loading sections...</div>
      ) : error ? (
        <div className="text-red-600">Error: {error}</div>
      ) : sections.length === 0 ? (
        <div className="text-center py-12 bg-white rounded-xl border border-gray-200">
          <p className="text-gray-500">No section data available.</p>
          <p className="text-sm text-gray-400 mt-1">
            Add data-section attributes to your landing page sections to track engagement.
          </p>
        </div>
      ) : (
        <>
          {/* Funnel visualization */}
          <div className="bg-white rounded-xl border border-gray-200 p-5">
            <h2 className="text-lg font-semibold text-gray-900 mb-4">Section Funnel</h2>
            <div className="space-y-2">
              {sections.map((section, idx) => {
                const widthPercent = Math.max((section.view_rate ?? 0) * 100, 2);
                const dropOff = idx > 0
                  ? ((sections[idx - 1]?.view_rate ?? 0) - (section.view_rate ?? 0)) * 100
                  : 0;
                return (
                  <div key={section.name} className="flex items-center gap-3">
                    <div className="w-32 text-sm text-gray-700 text-right truncate" title={section.name}>
                      {section.name}
                    </div>
                    <div className="flex-1">
                      <div
                        className={`h-8 rounded flex items-center px-2 text-xs font-medium text-white ${
                          dropOff > 20 ? 'bg-red-500' : dropOff > 10 ? 'bg-yellow-500' : 'bg-blue-500'
                        }`}
                        style={{ width: `${widthPercent}%`, minWidth: '40px' }}
                      >
                        {((section.view_rate ?? 0) * 100).toFixed(1)}%
                      </div>
                    </div>
                    {dropOff > 5 && (
                      <span className="text-xs text-red-500 whitespace-nowrap">
                        -{dropOff.toFixed(1)}%
                      </span>
                    )}
                  </div>
                );
              })}
            </div>
          </div>

          {/* Table */}
          <div className="bg-white rounded-xl border border-gray-200 overflow-hidden">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Section</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">View Rate</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Avg View Duration</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Click Rate</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Top Clicked Elements</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {sections.map((section, idx) => (
                  <tr key={section.name} className={`hover:bg-gray-50 ${getDropOffClass(idx)}`}>
                    <td className="px-4 py-3 text-sm text-gray-900 font-medium">{section.name}</td>
                    <td className="px-4 py-3 text-sm">
                      <div className="flex items-center gap-2">
                        <div className="w-20 bg-gray-200 rounded-full h-2">
                          <div
                            className="bg-blue-600 h-2 rounded-full"
                            style={{ width: `${Math.min((section.view_rate ?? 0) * 100, 100)}%` }}
                          />
                        </div>
                        <span className="text-gray-700">
                          {((section.view_rate ?? 0) * 100).toFixed(1)}%
                        </span>
                      </div>
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-700">
                      {formatDuration(section.avg_view_duration ?? 0)}
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-700">
                      {((section.click_rate ?? 0) * 100).toFixed(1)}%
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-500">
                      {section.top_clicks && section.top_clicks.length > 0 ? (
                        <div className="space-y-1">
                          {section.top_clicks.slice(0, 3).map((click, i) => (
                            <div key={i} className="flex items-center gap-1">
                              <span className="text-gray-700">{click.text || click.selector}</span>
                              <span className="text-xs text-gray-400">({click.count})</span>
                            </div>
                          ))}
                        </div>
                      ) : (
                        '-'
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}
