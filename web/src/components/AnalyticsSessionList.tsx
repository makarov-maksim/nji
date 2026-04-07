import { Fragment, useEffect, useState, useCallback } from 'react';
import { listAnalyticsSessions, getAnalyticsSession } from '../api';
import type { AnalyticsSession, AnalyticsEvent } from '../api';

const PER_PAGE = 20;

const EVENT_STYLES: Record<string, { bg: string; text: string; icon: string }> = {
  pageview: { bg: 'bg-blue-100', text: 'text-blue-800', icon: 'eye' },
  scroll: { bg: 'bg-gray-100', text: 'text-gray-800', icon: 'arrows-up-down' },
  click: { bg: 'bg-indigo-100', text: 'text-indigo-800', icon: 'cursor' },
  hover: { bg: 'bg-purple-100', text: 'text-purple-800', icon: 'hand' },
  form_submit: { bg: 'bg-green-100', text: 'text-green-800', icon: 'check' },
  rage_click: { bg: 'bg-red-100', text: 'text-red-800', icon: 'exclamation' },
  section_view: { bg: 'bg-teal-100', text: 'text-teal-800', icon: 'square' },
};

function truncate(str: string, len: number): string {
  if (!str) return '-';
  return str.length > len ? str.slice(0, len) + '...' : str;
}

function formatDuration(seconds: number): string {
  if (!seconds || seconds === 0) return '0s';
  const m = Math.floor(seconds / 60);
  const s = Math.round(seconds % 60);
  if (m === 0) return `${s}s`;
  return `${m}m ${s}s`;
}

export default function AnalyticsSessionList({ projectID }: { projectID: string }) {
  const [sessions, setSessions] = useState<AnalyticsSession[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [expandedEvents, setExpandedEvents] = useState<AnalyticsEvent[]>([]);
  const [eventsLoading, setEventsLoading] = useState(false);

  // Filters
  const [dateFrom, setDateFrom] = useState('');
  const [dateTo, setDateTo] = useState('');
  const [appliedFrom, setAppliedFrom] = useState('');
  const [appliedTo, setAppliedTo] = useState('');
  const [showBouncesOnly, setShowBouncesOnly] = useState(false);
  const [showConversionsOnly, setShowConversionsOnly] = useState(false);

  // Pagination
  const [page, setPage] = useState(1);
  const [hasMore, setHasMore] = useState(false);

  const fetchSessions = useCallback(async (p: number, from: string, to: string) => {
    setLoading(true);
    setError('');
    try {
      const data = await listAnalyticsSessions(projectID, {
        page: p,
        per_page: PER_PAGE,
        date_from: from || undefined,
        date_to: to || undefined,
        is_bounce: showBouncesOnly ? true : undefined,
        has_conversion: showConversionsOnly ? true : undefined,
      });
      const items = Array.isArray(data) ? data : [];
      setSessions(items);
      setHasMore(items.length === PER_PAGE);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load sessions');
    } finally {
      setLoading(false);
    }
  }, [projectID, showBouncesOnly, showConversionsOnly]);

  useEffect(() => {
    fetchSessions(page, appliedFrom, appliedTo);
  }, [projectID, page, appliedFrom, appliedTo, fetchSessions]);

  const handleApplyFilter = () => {
    setPage(1);
    setAppliedFrom(dateFrom);
    setAppliedTo(dateTo);
  };

  const toggleExpand = async (session: AnalyticsSession) => {
    if (expandedId === session.id) {
      setExpandedId(null);
      setExpandedEvents([]);
      return;
    }
    setExpandedId(session.id);
    setEventsLoading(true);
    try {
      const data = await getAnalyticsSession(projectID, session.session_id);
      setExpandedEvents(data.events ?? []);
    } catch {
      setExpandedEvents([]);
    } finally {
      setEventsLoading(false);
    }
  };

  const getEventStyle = (eventType: string) => {
    return EVENT_STYLES[eventType] || { bg: 'bg-gray-100', text: 'text-gray-800', icon: 'circle' };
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
          <label className="flex items-center gap-2 text-sm text-gray-700 cursor-pointer">
            <input
              type="checkbox"
              checked={showBouncesOnly}
              onChange={(e) => {
                setShowBouncesOnly(e.target.checked);
                setPage(1);
              }}
              className="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
            />
            Bounces only
          </label>
          <label className="flex items-center gap-2 text-sm text-gray-700 cursor-pointer">
            <input
              type="checkbox"
              checked={showConversionsOnly}
              onChange={(e) => {
                setShowConversionsOnly(e.target.checked);
                setPage(1);
              }}
              className="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
            />
            Conversions only
          </label>
        </div>
      </div>

      {/* Content */}
      {loading ? (
        <div className="text-gray-500">Loading sessions...</div>
      ) : error ? (
        <div className="text-red-600">Error: {error}</div>
      ) : sessions.length === 0 ? (
        <div className="text-center py-12 bg-white rounded-xl border border-gray-200">
          <p className="text-gray-500">No sessions found.</p>
        </div>
      ) : (
        <>
          <div className="bg-white rounded-xl border border-gray-200 overflow-hidden">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Visitor</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Page URL</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Device</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Duration</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Scroll Depth</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Status</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Started</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {sessions.map((session) => (
                  <Fragment key={session.id}>
                    <tr
                      className="hover:bg-gray-50 cursor-pointer"
                      onClick={() => toggleExpand(session)}
                    >
                      <td className="px-4 py-3 text-sm text-gray-900 font-mono">
                        {truncate(session.visitor_id, 8)}
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-700" title={session.page_url}>
                        {truncate(session.page_url, 30)}
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-500">{session.device_type || '-'}</td>
                      <td className="px-4 py-3 text-sm text-gray-700">{formatDuration(session.duration_seconds)}</td>
                      <td className="px-4 py-3 text-sm">
                        <div className="flex items-center gap-2">
                          <div className="w-16 bg-gray-200 rounded-full h-2">
                            <div
                              className="bg-blue-600 h-2 rounded-full"
                              style={{ width: `${Math.min((session.max_scroll_depth ?? 0) * 100, 100)}%` }}
                            />
                          </div>
                          <span className="text-gray-500 text-xs">
                            {((session.max_scroll_depth ?? 0) * 100).toFixed(0)}%
                          </span>
                        </div>
                      </td>
                      <td className="px-4 py-3 text-sm">
                        <div className="flex gap-1">
                          {session.is_bounce && (
                            <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800">
                              Bounce
                            </span>
                          )}
                          {session.has_conversion && (
                            <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
                              Conversion
                            </span>
                          )}
                          {!session.is_bounce && !session.has_conversion && (
                            <span className="text-gray-400">-</span>
                          )}
                        </div>
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-500">
                        {new Date(session.started_at).toLocaleString()}
                      </td>
                    </tr>
                    {expandedId === session.id && (
                      <tr>
                        <td colSpan={7} className="px-4 py-4 bg-gray-50">
                          <div className="mb-2 text-sm text-gray-500">
                            <strong>Browser:</strong> {session.browser} | <strong>OS:</strong> {session.os}
                            {session.utm_source && (
                              <> | <strong>UTM:</strong> {session.utm_source}</>
                            )}
                          </div>
                          {eventsLoading ? (
                            <div className="text-sm text-gray-500">Loading events...</div>
                          ) : expandedEvents.length === 0 ? (
                            <div className="text-sm text-gray-400">No events recorded.</div>
                          ) : (
                            <div className="space-y-2 max-h-80 overflow-y-auto">
                              <h4 className="text-xs font-semibold text-gray-500 uppercase">Event Timeline</h4>
                              <ol className="relative border-l border-gray-300 ml-3 space-y-3">
                                {expandedEvents.map((event) => {
                                  const style = getEventStyle(event.event_type);
                                  return (
                                    <li key={event.id} className="ml-4">
                                      <div className={`absolute -left-2 w-4 h-4 rounded-full ${style.bg} border-2 border-white`} />
                                      <div className="flex items-start gap-2">
                                        <span className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-medium ${style.bg} ${style.text}`}>
                                          {event.event_type}
                                        </span>
                                        <span className="text-xs text-gray-400">
                                          {new Date(event.timestamp).toLocaleTimeString()}
                                        </span>
                                      </div>
                                      <div className="text-sm text-gray-700 mt-0.5">
                                        {event.element_text && (
                                          <span className="font-medium">{truncate(event.element_text, 50)}</span>
                                        )}
                                        {event.section_name && (
                                          <span className="text-gray-500 ml-2">[{event.section_name}]</span>
                                        )}
                                        {event.element_selector && !event.element_text && (
                                          <span className="text-gray-400 font-mono text-xs">{truncate(event.element_selector, 40)}</span>
                                        )}
                                      </div>
                                    </li>
                                  );
                                })}
                              </ol>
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
