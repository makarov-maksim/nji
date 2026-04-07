import { useState } from 'react';
import AnalyticsDashboard from './AnalyticsDashboard';
import AnalyticsSessionList from './AnalyticsSessionList';
import AnalyticsSections from './AnalyticsSections';
import AnalyticsExport from './AnalyticsExport';

type SubTab = 'overview' | 'sessions' | 'sections' | 'export';

const subTabs: { key: SubTab; label: string }[] = [
  { key: 'overview', label: 'Overview' },
  { key: 'sessions', label: 'Sessions' },
  { key: 'sections', label: 'Sections' },
  { key: 'export', label: 'Export' },
];

export default function AnalyticsTabs({ projectID }: { projectID: string }) {
  const [activeSubTab, setActiveSubTab] = useState<SubTab>('overview');

  return (
    <div>
      {/* Sub-tab bar */}
      <div className="border-b border-gray-200 mb-6">
        <nav className="flex space-x-6">
          {subTabs.map((tab) => (
            <button
              key={tab.key}
              onClick={() => setActiveSubTab(tab.key)}
              className={`py-2 px-1 border-b-2 text-sm font-medium transition-colors ${
                activeSubTab === tab.key
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {/* Sub-tab content */}
      {activeSubTab === 'overview' && <AnalyticsDashboard projectID={projectID} />}
      {activeSubTab === 'sessions' && <AnalyticsSessionList projectID={projectID} />}
      {activeSubTab === 'sections' && <AnalyticsSections projectID={projectID} />}
      {activeSubTab === 'export' && <AnalyticsExport projectID={projectID} />}
    </div>
  );
}
