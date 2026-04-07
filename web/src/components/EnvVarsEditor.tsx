import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import { listEnvVars, setEnvVars, deleteEnvVar } from '../api';
import type { EnvVar } from '../api';

export default function EnvVarsEditor({ projectID }: { projectID: string }) {
  const [envVars, setEnvVarsList] = useState<EnvVar[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  // New variable form
  const [newKey, setNewKey] = useState('');
  const [newValue, setNewValue] = useState('');
  const [newIsBuildArg, setNewIsBuildArg] = useState(false);

  // Bulk update buffer
  const [pendingVars, setPendingVars] = useState<{ key: string; value: string; is_build_arg: boolean }[]>([]);

  const fetchEnvVars = async () => {
    try {
      const data = await listEnvVars(projectID);
      setEnvVarsList(Array.isArray(data) ? data : []);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load env vars');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchEnvVars();
  }, [projectID]);

  const handleAdd = (e: FormEvent) => {
    e.preventDefault();
    if (!newKey.trim()) return;
    setPendingVars((prev) => [...prev, { key: newKey.trim(), value: newValue, is_build_arg: newIsBuildArg }]);
    setNewKey('');
    setNewValue('');
    setNewIsBuildArg(false);
  };

  const handleRemovePending = (index: number) => {
    setPendingVars((prev) => prev.filter((_, i) => i !== index));
  };

  const handleSaveAll = async () => {
    if (pendingVars.length === 0) return;
    setSaving(true);
    try {
      await setEnvVars(projectID, pendingVars);
      setPendingVars([]);
      await fetchEnvVars();
    } catch {
      // ignore
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (key: string) => {
    if (!confirm(`Delete environment variable "${key}"?`)) return;
    try {
      await deleteEnvVar(projectID, key);
      await fetchEnvVars();
    } catch {
      // ignore
    }
  };

  if (loading) return <div className="text-gray-500">Loading environment variables...</div>;
  if (error) return <div className="text-red-600">Error: {error}</div>;

  return (
    <div className="space-y-6">
      {/* Existing vars */}
      <div className="bg-white rounded-xl border border-gray-200 overflow-hidden">
        <div className="px-5 py-4 border-b border-gray-200">
          <h2 className="text-lg font-semibold text-gray-900">Environment Variables</h2>
        </div>

        {envVars.length === 0 ? (
          <div className="p-5 text-sm text-gray-500">No environment variables set</div>
        ) : (
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Key</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Build Arg</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-200">
              {envVars.map((v) => (
                <tr key={v.key} className="hover:bg-gray-50">
                  <td className="px-4 py-3 text-sm font-mono text-gray-900">{v.key}</td>
                  <td className="px-4 py-3 text-sm text-gray-500">
                    {v.is_build_arg ? (
                      <span className="text-xs bg-blue-100 text-blue-800 px-2 py-0.5 rounded-full">Yes</span>
                    ) : (
                      'No'
                    )}
                  </td>
                  <td className="px-4 py-3 text-right">
                    <button
                      onClick={() => handleDelete(v.key)}
                      className="text-sm text-red-600 hover:text-red-800 font-medium"
                    >
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {/* Add form */}
      <div className="bg-white rounded-xl border border-gray-200 p-5">
        <h3 className="text-sm font-semibold text-gray-900 mb-4">Add Variable</h3>
        <form onSubmit={handleAdd} className="flex items-end gap-3">
          <div className="flex-1">
            <label className="block text-xs font-medium text-gray-500 mb-1">Key</label>
            <input
              type="text"
              value={newKey}
              onChange={(e) => setNewKey(e.target.value)}
              className="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="MY_VAR"
            />
          </div>
          <div className="flex-1">
            <label className="block text-xs font-medium text-gray-500 mb-1">Value</label>
            <input
              type="text"
              value={newValue}
              onChange={(e) => setNewValue(e.target.value)}
              className="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="value"
            />
          </div>
          <label className="flex items-center gap-2 text-sm text-gray-700 whitespace-nowrap pb-1">
            <input
              type="checkbox"
              checked={newIsBuildArg}
              onChange={(e) => setNewIsBuildArg(e.target.checked)}
              className="rounded border-gray-300"
            />
            Build Arg
          </label>
          <button
            type="submit"
            className="bg-gray-800 text-white px-4 py-2 rounded-lg text-sm font-medium hover:bg-gray-900 transition-colors"
          >
            Add
          </button>
        </form>
      </div>

      {/* Pending vars */}
      {pendingVars.length > 0 && (
        <div className="bg-white rounded-xl border border-gray-200 p-5">
          <h3 className="text-sm font-semibold text-gray-900 mb-4">Pending Changes</h3>
          <ul className="space-y-2 mb-4">
            {pendingVars.map((v, i) => (
              <li key={i} className="flex items-center justify-between text-sm">
                <span className="font-mono text-gray-900">{v.key}={v.value}</span>
                <button
                  onClick={() => handleRemovePending(i)}
                  className="text-red-600 hover:text-red-800 text-xs"
                >
                  Remove
                </button>
              </li>
            ))}
          </ul>
          <button
            onClick={handleSaveAll}
            disabled={saving}
            className="bg-blue-600 text-white px-4 py-2 rounded-lg text-sm font-medium hover:bg-blue-700 disabled:opacity-50 transition-colors"
          >
            {saving ? 'Saving...' : 'Save All'}
          </button>
        </div>
      )}
    </div>
  );
}
