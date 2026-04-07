import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { getProject, triggerDeploy, deleteProject, listDomains, getLeadCount } from '../api';
import type { Project, Domain } from '../api';
import DeploymentsList from '../components/DeploymentsList';
import EnvVarsEditor from '../components/EnvVarsEditor';
import DomainsManager from '../components/DomainsManager';
import LogViewer from '../components/LogViewer';
import MetricsPanel from '../components/MetricsPanel';
import LeadsList from '../components/LeadsList';
import AnalyticsTabs from '../components/AnalyticsTabs';

const statusColors: Record<string, string> = {
  running: 'bg-green-100 text-green-800',
  stopped: 'bg-gray-100 text-gray-800',
  error: 'bg-red-100 text-red-800',
  building: 'bg-yellow-100 text-yellow-800',
};

type Tab = 'overview' | 'deployments' | 'environment' | 'domains' | 'logs' | 'leads' | 'analytics';

export default function ProjectDetail() {
  const { id } = useParams<{ id: string }>();
  const [project, setProject] = useState<Project | null>(null);
  const [domains, setDomains] = useState<Domain[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [activeTab, setActiveTab] = useState<Tab>('overview');
  const [deploying, setDeploying] = useState(false);
  const [leadCount, setLeadCount] = useState<number | null>(null);

  const fetchProject = async () => {
    if (!id) return;
    try {
      const p = await getProject(id);
      setProject(p);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load project');
    } finally {
      setLoading(false);
    }
  };

  const fetchDomains = async () => {
    if (!id) return;
    try {
      const data = await listDomains(id);
      setDomains(Array.isArray(data) ? data : []);
    } catch {
      // ignore
    }
  };

  const fetchLeadCount = async () => {
    if (!id) return;
    try {
      const data = await getLeadCount(id);
      setLeadCount(data.count);
    } catch {
      // ignore
    }
  };

  useEffect(() => {
    fetchProject();
    fetchDomains();
    fetchLeadCount();
  }, [id]);

  const handleDeploy = async () => {
    if (!id) return;
    setDeploying(true);
    try {
      await triggerDeploy(id, { source: 'manual' });
      await fetchProject();
    } catch {
      // ignore
    } finally {
      setDeploying(false);
    }
  };

  const handleDelete = async () => {
    if (!id || !confirm('Are you sure you want to delete this project?')) return;
    try {
      await deleteProject(id);
      window.location.href = '/';
    } catch {
      // ignore
    }
  };

  if (loading) return <div className="text-gray-500">Loading...</div>;
  if (error) return <div className="text-red-600">Error: {error}</div>;
  if (!project) return <div className="text-gray-500">Project not found</div>;

  const tabs: { key: Tab; label: string }[] = [
    { key: 'overview', label: 'Overview' },
    { key: 'deployments', label: 'Deployments' },
    { key: 'environment', label: 'Environment' },
    { key: 'domains', label: 'Domains' },
    { key: 'logs', label: 'Logs' },
    { key: 'leads', label: leadCount !== null ? `Leads (${leadCount})` : 'Leads' },
    { key: 'analytics', label: 'Analytics' },
  ];

  const statusClass = statusColors[project.status] || 'bg-gray-100 text-gray-800';

  return (
    <div>
      <div className="mb-6">
        <Link to="/" className="text-sm text-gray-500 hover:text-gray-700">
          &larr; Back to projects
        </Link>
      </div>

      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">
            {project.display_name || project.name}
          </h1>
          <p className="text-sm text-gray-500 font-mono">{project.name}</p>
        </div>
        <span className={`inline-flex items-center px-3 py-1 rounded-full text-sm font-medium ${statusClass}`}>
          {project.status}
        </span>
      </div>

      {/* Tabs */}
      <div className="border-b border-gray-200 mb-6">
        <nav className="flex space-x-8">
          {tabs.map((tab) => (
            <button
              key={tab.key}
              onClick={() => setActiveTab(tab.key)}
              className={`py-3 px-1 border-b-2 text-sm font-medium transition-colors ${
                activeTab === tab.key
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {/* Tab content */}
      {activeTab === 'overview' && (
        <div className="space-y-6">
          {/* Quick actions */}
          <div className="bg-white rounded-xl border border-gray-200 p-5">
            <h2 className="text-lg font-semibold text-gray-900 mb-4">Quick Actions</h2>
            <div className="flex gap-3">
              <button
                onClick={handleDeploy}
                disabled={deploying}
                className="bg-blue-600 text-white px-4 py-2 rounded-lg text-sm font-medium hover:bg-blue-700 disabled:opacity-50 transition-colors"
              >
                {deploying ? 'Deploying...' : 'Deploy'}
              </button>
              <button
                onClick={handleDelete}
                className="bg-red-600 text-white px-4 py-2 rounded-lg text-sm font-medium hover:bg-red-700 transition-colors"
              >
                Delete Project
              </button>
            </div>
          </div>

          {/* Metrics */}
          <MetricsPanel projectID={id!} />

          {/* Project info */}
          <div className="bg-white rounded-xl border border-gray-200 p-5">
            <h2 className="text-lg font-semibold text-gray-900 mb-4">Project Info</h2>
            <dl className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <dt className="text-gray-500">Git URL</dt>
                <dd className="text-gray-900 font-mono">{project.git_url || 'Not set'}</dd>
              </div>
              <div>
                <dt className="text-gray-500">Branch</dt>
                <dd className="text-gray-900">{project.git_branch}</dd>
              </div>
              <div>
                <dt className="text-gray-500">Node Version</dt>
                <dd className="text-gray-900">{project.node_version}</dd>
              </div>
              <div>
                <dt className="text-gray-500">Port</dt>
                <dd className="text-gray-900">{project.port}</dd>
              </div>
              <div>
                <dt className="text-gray-500">Build Command</dt>
                <dd className="text-gray-900 font-mono">{project.build_command}</dd>
              </div>
              <div>
                <dt className="text-gray-500">Created</dt>
                <dd className="text-gray-900">{new Date(project.created_at).toLocaleString()}</dd>
              </div>
            </dl>
          </div>

          {/* Domains summary */}
          {domains.length > 0 && (
            <div className="bg-white rounded-xl border border-gray-200 p-5">
              <h2 className="text-lg font-semibold text-gray-900 mb-4">Domains</h2>
              <ul className="space-y-2">
                {domains.map((d) => (
                  <li key={d.id} className="flex items-center gap-2 text-sm">
                    <span className="text-gray-900">{d.domain}</span>
                    {d.is_primary && (
                      <span className="text-xs bg-blue-100 text-blue-800 px-2 py-0.5 rounded-full">
                        primary
                      </span>
                    )}
                    <span
                      className={`text-xs px-2 py-0.5 rounded-full ${
                        d.ssl_status === 'active'
                          ? 'bg-green-100 text-green-800'
                          : 'bg-gray-100 text-gray-600'
                      }`}
                    >
                      SSL: {d.ssl_status}
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      )}

      {activeTab === 'deployments' && <DeploymentsList projectID={id!} />}
      {activeTab === 'environment' && <EnvVarsEditor projectID={id!} />}
      {activeTab === 'domains' && <DomainsManager projectID={id!} />}
      {activeTab === 'logs' && <LogViewer projectID={id!} />}
      {activeTab === 'leads' && <LeadsList projectID={id!} />}
      {activeTab === 'analytics' && <AnalyticsTabs projectID={id!} />}
    </div>
  );
}
