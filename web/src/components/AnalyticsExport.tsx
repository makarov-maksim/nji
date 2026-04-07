import { useState } from 'react';
import { getAnalyticsExportURL, getAnalyticsSections, getAnalyticsOverview } from '../api';
import type { AnalyticsOverview, SectionAnalytics } from '../api';

const PROMPT_TEMPLATE = `\u041F\u0440\u043E\u0430\u043D\u0430\u043B\u0438\u0437\u0438\u0440\u0443\u0439 \u0434\u0430\u043D\u043D\u044B\u0435 \u043E \u043F\u043E\u0432\u0435\u0434\u0435\u043D\u0438\u0438 \u043F\u043E\u043B\u044C\u0437\u043E\u0432\u0430\u0442\u0435\u043B\u0435\u0439 \u043D\u0430 \u043B\u0435\u043D\u0434\u0438\u043D\u0433\u0435 \u0438 \u043F\u0440\u0435\u0434\u043E\u0441\u0442\u0430\u0432\u044C:

1. \u041A\u043B\u044E\u0447\u0435\u0432\u044B\u0435 \u0432\u044B\u0432\u043E\u0434\u044B \u043E \u0432\u043E\u0432\u043B\u0435\u0447\u0451\u043D\u043D\u043E\u0441\u0442\u0438 \u043F\u043E\u043B\u044C\u0437\u043E\u0432\u0430\u0442\u0435\u043B\u0435\u0439
2. \u041A\u0430\u043A\u0438\u0435 \u0441\u0435\u043A\u0446\u0438\u0438 \u0440\u0430\u0431\u043E\u0442\u0430\u044E\u0442 \u0445\u043E\u0440\u043E\u0448\u043E, \u043A\u0430\u043A\u0438\u0435 \u043F\u043B\u043E\u0445\u043E
3. \u0422\u043E\u0447\u043A\u0438 \u0442\u0440\u0435\u043D\u0438\u044F \u0438 \u0431\u043B\u043E\u043A\u0435\u0440\u044B \u043A\u043E\u043D\u0432\u0435\u0440\u0441\u0438\u0438
4. \u041A\u043E\u043D\u043A\u0440\u0435\u0442\u043D\u044B\u0435 \u0440\u0435\u043A\u043E\u043C\u0435\u043D\u0434\u0430\u0446\u0438\u0438 \u0434\u043B\u044F \u043F\u043E\u0432\u044B\u0448\u0435\u043D\u0438\u044F \u043A\u043E\u043D\u0432\u0435\u0440\u0441\u0438\u0438

\u041E\u0441\u043E\u0431\u043E\u0435 \u0432\u043D\u0438\u043C\u0430\u043D\u0438\u0435 \u043E\u0431\u0440\u0430\u0442\u0438 \u043D\u0430:
- \u0412\u043E\u0440\u043E\u043D\u043A\u0443 \u043F\u0440\u043E\u0441\u043C\u043E\u0442\u0440\u0430 \u0441\u0435\u043A\u0446\u0438\u0439 (\u0433\u0434\u0435 \u043F\u043E\u043B\u044C\u0437\u043E\u0432\u0430\u0442\u0435\u043B\u0438 \u0443\u0445\u043E\u0434\u044F\u0442)
- Rage clicks (\u043F\u0440\u0438\u0437\u043D\u0430\u043A\u0438 \u0444\u0440\u0443\u0441\u0442\u0440\u0430\u0446\u0438\u0438)
- \u0420\u0430\u0437\u043D\u0438\u0446\u0443 \u043F\u043E\u0432\u0435\u0434\u0435\u043D\u0438\u044F \u043D\u0430 \u0434\u0435\u0441\u043A\u0442\u043E\u043F\u0435 \u0438 \u043C\u043E\u0431\u0438\u043B\u044C\u043D\u044B\u0445
- \u0421\u0432\u044F\u0437\u044C \u043C\u0435\u0436\u0434\u0443 \u0433\u043B\u0443\u0431\u0438\u043D\u043E\u0439 \u0441\u043A\u0440\u043E\u043B\u043B\u0430 \u0438 \u043A\u043E\u043D\u0432\u0435\u0440\u0441\u0438\u0435\u0439

\u0414\u0430\u043D\u043D\u044B\u0435:
[\u0432\u0441\u0442\u0430\u0432\u044C\u0442\u0435 JSON \u0438\u0437 \u0441\u043A\u0430\u0447\u0430\u043D\u043D\u043E\u0433\u043E \u0444\u0430\u0439\u043B\u0430]`;

export default function AnalyticsExport({ projectID }: { projectID: string }) {
  const [dateFrom, setDateFrom] = useState('');
  const [dateTo, setDateTo] = useState('');
  const [copied, setCopied] = useState(false);
  const [previewOpen, setPreviewOpen] = useState(false);
  const [previewData, setPreviewData] = useState<{ overview: AnalyticsOverview | null; sections: SectionAnalytics[] } | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);

  const handleDownload = () => {
    const url = getAnalyticsExportURL(projectID, dateFrom || undefined, dateTo || undefined);
    window.open(url, '_blank');
  };

  const handleCopyPrompt = async () => {
    try {
      await navigator.clipboard.writeText(PROMPT_TEMPLATE);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Fallback for browsers that don't support clipboard API
      const textarea = document.createElement('textarea');
      textarea.value = PROMPT_TEMPLATE;
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand('copy');
      document.body.removeChild(textarea);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  const handleTogglePreview = async () => {
    if (previewOpen) {
      setPreviewOpen(false);
      return;
    }
    setPreviewOpen(true);
    if (previewData) return;
    setPreviewLoading(true);
    try {
      const [overview, sections] = await Promise.all([
        getAnalyticsOverview(projectID, dateFrom || undefined, dateTo || undefined).catch(() => null),
        getAnalyticsSections(projectID, dateFrom || undefined, dateTo || undefined).catch(() => []),
      ]);
      setPreviewData({
        overview,
        sections: Array.isArray(sections) ? sections : [],
      });
    } catch {
      setPreviewData({ overview: null, sections: [] });
    } finally {
      setPreviewLoading(false);
    }
  };

  return (
    <div className="space-y-4">
      {/* Date range selector */}
      <div className="bg-white rounded-xl border border-gray-200 p-5">
        <h2 className="text-lg font-semibold text-gray-900 mb-4">Export Analytics Data</h2>
        <div className="flex flex-wrap items-end gap-3">
          <div>
            <label className="block text-xs font-medium text-gray-500 mb-1">From</label>
            <input
              type="date"
              value={dateFrom}
              onChange={(e) => {
                setDateFrom(e.target.value);
                setPreviewData(null);
              }}
              className="px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-500 mb-1">To</label>
            <input
              type="date"
              value={dateTo}
              onChange={(e) => {
                setDateTo(e.target.value);
                setPreviewData(null);
              }}
              className="px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <button
            onClick={handleDownload}
            className="px-4 py-2 bg-gray-800 text-white text-sm rounded-lg hover:bg-gray-900 font-medium transition-colors"
          >
            Download JSON
          </button>
        </div>
      </div>

      {/* Preview */}
      <div className="bg-white rounded-xl border border-gray-200 p-5">
        <button
          onClick={handleTogglePreview}
          className="flex items-center gap-2 text-sm font-medium text-gray-700 hover:text-gray-900"
        >
          <span className={`transform transition-transform ${previewOpen ? 'rotate-90' : ''}`}>
            &#9654;
          </span>
          Data Preview
        </button>
        {previewOpen && (
          <div className="mt-4">
            {previewLoading ? (
              <div className="text-sm text-gray-500">Loading preview...</div>
            ) : previewData ? (
              <pre className="bg-gray-50 rounded-lg p-4 text-xs text-gray-700 overflow-auto max-h-64 font-mono">
                {JSON.stringify(previewData, null, 2)}
              </pre>
            ) : (
              <div className="text-sm text-gray-400">No data available.</div>
            )}
          </div>
        )}
      </div>

      {/* Prompt template */}
      <div className="bg-white rounded-xl border border-gray-200 p-5">
        <div className="flex items-center justify-between mb-3">
          <h2 className="text-lg font-semibold text-gray-900">AI Analysis Prompt</h2>
          <button
            onClick={handleCopyPrompt}
            className="px-3 py-1.5 text-sm border border-gray-300 rounded-lg hover:bg-gray-50 font-medium transition-colors"
          >
            {copied ? 'Copied!' : 'Copy'}
          </button>
        </div>
        <p className="text-sm text-gray-500 mb-3">
          Download the JSON export above, then paste it into an AI assistant along with this prompt:
        </p>
        <textarea
          readOnly
          value={PROMPT_TEMPLATE}
          className="w-full h-64 px-4 py-3 bg-gray-50 border border-gray-200 rounded-lg text-sm text-gray-700 font-mono resize-none focus:outline-none"
        />
      </div>
    </div>
  );
}
