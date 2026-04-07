import { useEffect, useState, useRef } from 'react';
import { listDeployments, rollback, uploadDeploy, triggerDeploy } from '../api';
import type { Deployment } from '../api';

const statusColors: Record<string, string> = {
  running: 'bg-green-100 text-green-800',
  success: 'bg-green-100 text-green-800',
  failed: 'bg-red-100 text-red-800',
  building: 'bg-yellow-100 text-yellow-800',
  deploying: 'bg-blue-100 text-blue-800',
  pending: 'bg-gray-100 text-gray-600',
  stopped: 'bg-gray-100 text-gray-600',
};

function shortCommit(commit?: string) {
  if (!commit) return '-';
  return commit.substring(0, 7);
}

function DeployPanel({ projectID, onDeploy }: { projectID: string; onDeploy: () => void }) {
  const fileRef = useRef<HTMLInputElement>(null);
  const [deploying, setDeploying] = useState(false);
  const [deployError, setDeployError] = useState('');
  const [gitRef, setGitRef] = useState('');
  const [imageName, setImageName] = useState('');

  const handleUpload = async () => {
    const file = fileRef.current?.files?.[0];
    if (!file) return;
    setDeploying(true);
    setDeployError('');
    try {
      await uploadDeploy(projectID, file);
      if (fileRef.current) fileRef.current.value = '';
      onDeploy();
    } catch (err: unknown) {
      setDeployError(err instanceof Error ? err.message : 'Upload failed');
    } finally {
      setDeploying(false);
    }
  };

  const handleGitDeploy = async () => {
    setDeploying(true);
    setDeployError('');
    try {
      await triggerDeploy(projectID, { source: 'git', git_ref: gitRef || undefined });
      setGitRef('');
      onDeploy();
    } catch (err: unknown) {
      setDeployError(err instanceof Error ? err.message : 'Deploy failed');
    } finally {
      setDeploying(false);
    }
  };

  const handleImageDeploy = async () => {
    if (!imageName.trim()) return;
    setDeploying(true);
    setDeployError('');
    try {
      await triggerDeploy(projectID, { source: 'image', image: imageName });
      setImageName('');
      onDeploy();
    } catch (err: unknown) {
      setDeployError(err instanceof Error ? err.message : 'Deploy failed');
    } finally {
      setDeploying(false);
    }
  };

  return (
    <div className="bg-white rounded-xl border border-gray-200 p-5 mb-4">
      <h3 className="text-sm font-semibold text-gray-900 mb-3">New Deployment</h3>

      {deployError && (
        <div className="mb-3 p-2 bg-red-50 border border-red-200 text-red-700 text-xs rounded-lg">
          {deployError}
        </div>
      )}

      <div className="space-y-3">
        {/* Upload archive */}
        <div className="flex items-center gap-3">
          <input
            ref={fileRef}
            type="file"
            accept=".tar.gz,.tgz,.zip"
            className="text-sm text-gray-500 file:mr-3 file:py-1.5 file:px-3 file:rounded-lg file:border file:border-gray-300 file:text-sm file:font-medium file:bg-white file:text-gray-700 hover:file:bg-gray-50"
          />
          <button
            onClick={handleUpload}
            disabled={deploying}
            className="px-3 py-1.5 bg-blue-600 text-white text-sm rounded-lg hover:bg-blue-700 disabled:opacity-50 whitespace-nowrap"
          >
            {deploying ? 'Uploading...' : 'Upload & Deploy'}
          </button>
        </div>

        <div className="border-t border-gray-100 pt-3 flex items-end gap-3">
          {/* Git deploy */}
          <div className="flex-1">
            <label className="block text-xs text-gray-500 mb-1">Git branch/ref (optional)</label>
            <input
              type="text"
              value={gitRef}
              onChange={(e) => setGitRef(e.target.value)}
              placeholder="main"
              className="w-full px-2.5 py-1.5 border border-gray-300 rounded-lg text-sm"
            />
          </div>
          <button
            onClick={handleGitDeploy}
            disabled={deploying}
            className="px-3 py-1.5 bg-gray-800 text-white text-sm rounded-lg hover:bg-gray-900 disabled:opacity-50 whitespace-nowrap"
          >
            Deploy from Git
          </button>
        </div>

        <div className="border-t border-gray-100 pt-3 flex items-end gap-3">
          {/* Docker image deploy */}
          <div className="flex-1">
            <label className="block text-xs text-gray-500 mb-1">Docker image</label>
            <input
              type="text"
              value={imageName}
              onChange={(e) => setImageName(e.target.value)}
              placeholder="myregistry/myapp:latest"
              className="w-full px-2.5 py-1.5 border border-gray-300 rounded-lg text-sm"
            />
          </div>
          <button
            onClick={handleImageDeploy}
            disabled={deploying || !imageName.trim()}
            className="px-3 py-1.5 bg-purple-600 text-white text-sm rounded-lg hover:bg-purple-700 disabled:opacity-50 whitespace-nowrap"
          >
            Deploy Image
          </button>
        </div>
      </div>
    </div>
  );
}

export default function DeploymentsList({ projectID }: { projectID: string }) {
  const [deployments, setDeployments] = useState<Deployment[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const fetchDeployments = async () => {
    try {
      const data = await listDeployments(projectID);
      setDeployments(Array.isArray(data) ? data : []);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load deployments');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchDeployments();
  }, [projectID]);

  const handleRollback = async (deploymentID: string) => {
    if (!confirm('Are you sure you want to rollback to this deployment?')) return;
    try {
      await rollback(projectID, deploymentID);
      await fetchDeployments();
    } catch {
      // ignore
    }
  };

  return (
    <div>
      <DeployPanel projectID={projectID} onDeploy={fetchDeployments} />

      {loading ? (
        <div className="text-gray-500">Loading deployments...</div>
      ) : error ? (
        <div className="text-red-600">Error: {error}</div>
      ) : deployments.length === 0 ? (
        <div className="text-center py-12 bg-white rounded-xl border border-gray-200">
          <p className="text-gray-500">No deployments yet</p>
          <p className="text-sm text-gray-400 mt-1">Upload an archive or deploy from Git to get started</p>
        </div>
      ) : (
        <div className="bg-white rounded-xl border border-gray-200 overflow-hidden">
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Status</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Source</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Commit</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Created</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-200">
              {deployments.map((d) => {
                const colors = statusColors[d.status] || 'bg-gray-100 text-gray-600';
                return (
                  <tr key={d.id} className="hover:bg-gray-50">
                    <td className="px-4 py-3">
                      <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${colors}`}>
                        {d.status}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-700">{d.source}</td>
                    <td className="px-4 py-3 text-sm text-gray-700 font-mono">{shortCommit(d.git_commit)}</td>
                    <td className="px-4 py-3 text-sm text-gray-500">{new Date(d.created_at).toLocaleString()}</td>
                    <td className="px-4 py-3 text-right">
                      {(d.status === 'running' || d.status === 'success') && (
                        <button
                          onClick={() => handleRollback(d.id)}
                          className="text-sm text-blue-600 hover:text-blue-800 font-medium"
                        >
                          Rollback
                        </button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
