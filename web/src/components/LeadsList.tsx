import { Fragment, useEffect, useState } from 'react';
import { listLeads, deleteLead, exportLeadsURL } from '../api';
import type { Lead } from '../api';

const PER_PAGE = 20;

export default function LeadsList({ projectID }: { projectID: string }) {
  const [leads, setLeads] = useState<Lead[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [expandedId, setExpandedId] = useState<string | null>(null);

  // Filters
  const [dateFrom, setDateFrom] = useState('');
  const [dateTo, setDateTo] = useState('');
  const [appliedFrom, setAppliedFrom] = useState('');
  const [appliedTo, setAppliedTo] = useState('');

  // Pagination
  const [page, setPage] = useState(1);
  const [hasMore, setHasMore] = useState(false);

  const fetchLeads = async (p: number, from: string, to: string) => {
    setLoading(true);
    setError('');
    try {
      const data = await listLeads(projectID, {
        page: p,
        per_page: PER_PAGE,
        date_from: from || undefined,
        date_to: to || undefined,
      });
      const items = Array.isArray(data) ? data : [];
      setLeads(items);
      setHasMore(items.length === PER_PAGE);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load leads');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchLeads(page, appliedFrom, appliedTo);
  }, [projectID, page, appliedFrom, appliedTo]);

  const handleApplyFilter = () => {
    setPage(1);
    setAppliedFrom(dateFrom);
    setAppliedTo(dateTo);
  };

  const handleDelete = async (leadID: string) => {
    if (!confirm('Are you sure you want to delete this lead?')) return;
    try {
      await deleteLead(projectID, leadID);
      await fetchLeads(page, appliedFrom, appliedTo);
    } catch {
      // ignore
    }
  };

  const handleExport = () => {
    const url = exportLeadsURL(projectID, appliedFrom || undefined, appliedTo || undefined);
    window.open(url, '_blank');
  };

  const toggleExpand = (id: string) => {
    setExpandedId(expandedId === id ? null : id);
  };

  return (
    <div className="space-y-4">
      {/* Filters */}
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
          <div className="ml-auto">
            <button
              onClick={handleExport}
              className="px-4 py-2 bg-gray-800 text-white text-sm rounded-lg hover:bg-gray-900 font-medium transition-colors"
            >
              Export CSV
            </button>
          </div>
        </div>
      </div>

      {/* Content */}
      {loading ? (
        <div className="text-gray-500">Loading leads...</div>
      ) : error ? (
        <div className="text-red-600">Error: {error}</div>
      ) : leads.length === 0 ? (
        <div className="text-center py-12 bg-white rounded-xl border border-gray-200">
          <p className="text-gray-500">No leads yet.</p>
          <p className="text-sm text-gray-400 mt-1">
            Integrate the JS SDK to start collecting leads.
          </p>
        </div>
      ) : (
        <>
          <div className="bg-white rounded-xl border border-gray-200 overflow-hidden">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Name</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Phone</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">UTM Source</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Created At</th>
                  <th className="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {leads.map((lead) => (
                  <Fragment key={lead.id}>
                    <tr
                      className="hover:bg-gray-50 cursor-pointer"
                      onClick={() => toggleExpand(lead.id)}
                    >
                      <td className="px-4 py-3 text-sm text-gray-900">{lead.name || '-'}</td>
                      <td className="px-4 py-3 text-sm text-gray-700">{lead.phone || '-'}</td>
                      <td className="px-4 py-3 text-sm text-gray-500">{lead.utm_source || '-'}</td>
                      <td className="px-4 py-3 text-sm text-gray-500">
                        {new Date(lead.created_at).toLocaleString()}
                      </td>
                      <td className="px-4 py-3 text-right">
                        <button
                          onClick={(e) => {
                            e.stopPropagation();
                            handleDelete(lead.id);
                          }}
                          className="text-sm text-red-600 hover:text-red-800 font-medium"
                        >
                          Delete
                        </button>
                      </td>
                    </tr>
                    {expandedId === lead.id && (
                      <tr>
                        <td colSpan={5} className="px-4 py-4 bg-gray-50">
                          <div className="grid grid-cols-2 gap-4 text-sm">
                            <div>
                              <span className="text-gray-500">UTM Source:</span>{' '}
                              <span className="text-gray-900">{lead.utm_source || '-'}</span>
                            </div>
                            <div>
                              <span className="text-gray-500">UTM Medium:</span>{' '}
                              <span className="text-gray-900">{lead.utm_medium || '-'}</span>
                            </div>
                            <div>
                              <span className="text-gray-500">UTM Campaign:</span>{' '}
                              <span className="text-gray-900">{lead.utm_campaign || '-'}</span>
                            </div>
                            <div>
                              <span className="text-gray-500">UTM Term:</span>{' '}
                              <span className="text-gray-900">{lead.utm_term || '-'}</span>
                            </div>
                            <div>
                              <span className="text-gray-500">UTM Content:</span>{' '}
                              <span className="text-gray-900">{lead.utm_content || '-'}</span>
                            </div>
                          </div>
                          {lead.custom_fields && Object.keys(lead.custom_fields).length > 0 && (
                            <div className="mt-4">
                              <h4 className="text-xs font-semibold text-gray-500 uppercase mb-2">
                                Custom Fields
                              </h4>
                              <div className="grid grid-cols-2 gap-2 text-sm">
                                {Object.entries(lead.custom_fields).map(([key, value]) => (
                                  <div key={key}>
                                    <span className="text-gray-500">{key}:</span>{' '}
                                    <span className="text-gray-900">{String(value)}</span>
                                  </div>
                                ))}
                              </div>
                            </div>
                          )}
                        </td>
                      </tr>
                    )}
                  </Fragment>
                ))}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          <div className="flex items-center justify-between">
            <button
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              disabled={page === 1}
              className="px-3 py-1.5 text-sm border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Previous
            </button>
            <span className="text-sm text-gray-500">Page {page}</span>
            <button
              onClick={() => setPage((p) => p + 1)}
              disabled={!hasMore}
              className="px-3 py-1.5 text-sm border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Next
            </button>
          </div>
        </>
      )}
    </div>
  );
}
