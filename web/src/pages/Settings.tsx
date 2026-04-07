import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import { listApiKeys, createApiKey, deleteApiKey, listUsers, createUser, changePassword, deleteUser } from '../api';
import type { ApiKey, User } from '../api';

export default function Settings() {
  const [apiKeys, setApiKeys] = useState<ApiKey[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // API key create form
  const [newName, setNewName] = useState('');
  const [creating, setCreating] = useState(false);
  const [createdToken, setCreatedToken] = useState<string | null>(null);

  // User create form
  const [newEmail, setNewEmail] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [creatingUser, setCreatingUser] = useState(false);
  const [userMsg, setUserMsg] = useState('');

  // Password change
  const [changePwdUserId, setChangePwdUserId] = useState<string | null>(null);
  const [changePwdValue, setChangePwdValue] = useState('');

  const fetchKeys = async () => {
    try {
      const data = await listApiKeys();
      setApiKeys(Array.isArray(data) ? data : []);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load');
    } finally {
      setLoading(false);
    }
  };

  const fetchUsers = async () => {
    try {
      const data = await listUsers();
      setUsers(Array.isArray(data) ? data : []);
    } catch {
      // ignore
    }
  };

  useEffect(() => {
    fetchKeys();
    fetchUsers();
  }, []);

  const handleCreateKey = async (e: FormEvent) => {
    e.preventDefault();
    if (!newName.trim()) return;
    setCreating(true);
    setCreatedToken(null);
    try {
      const data = await createApiKey(newName.trim());
      setCreatedToken(data.key);
      setNewName('');
      await fetchKeys();
    } catch {
      // ignore
    } finally {
      setCreating(false);
    }
  };

  const handleDeleteKey = async (id: string) => {
    if (!confirm('Удалить API-ключ? Это действие необратимо.')) return;
    await deleteApiKey(id);
    await fetchKeys();
  };

  const handleCreateUser = async (e: FormEvent) => {
    e.preventDefault();
    if (!newEmail.trim() || !newPassword.trim()) return;
    setCreatingUser(true);
    setUserMsg('');
    try {
      await createUser(newEmail.trim(), newPassword);
      setNewEmail('');
      setNewPassword('');
      setUserMsg('Пользователь создан');
      await fetchUsers();
    } catch (err: unknown) {
      setUserMsg(err instanceof Error ? err.message : 'Ошибка создания');
    } finally {
      setCreatingUser(false);
    }
  };

  const handleChangePassword = async (userId: string) => {
    if (!changePwdValue.trim() || changePwdValue.length < 6) {
      alert('Пароль должен быть не менее 6 символов');
      return;
    }
    try {
      await changePassword(userId, changePwdValue);
      setChangePwdUserId(null);
      setChangePwdValue('');
      alert('Пароль изменён');
    } catch (err: unknown) {
      alert(err instanceof Error ? err.message : 'Ошибка смены пароля');
    }
  };

  const handleDeleteUser = async (userId: string) => {
    if (!confirm('Удалить пользователя? Все его API-ключи также будут удалены.')) return;
    try {
      await deleteUser(userId);
      await fetchUsers();
    } catch (err: unknown) {
      alert(err instanceof Error ? err.message : 'Ошибка удаления');
    }
  };

  return (
    <div className="max-w-3xl">
      <h1 className="text-2xl font-bold text-gray-900 mb-6">Settings</h1>

      {/* ========== Users ========== */}
      <div className="bg-white rounded-xl border border-gray-200 overflow-hidden mb-6">
        <div className="px-5 py-4 border-b border-gray-200">
          <h2 className="text-lg font-semibold text-gray-900">Пользователи</h2>
        </div>

        {users.length === 0 ? (
          <div className="p-5 text-sm text-gray-500">Нет пользователей</div>
        ) : (
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Email</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Роль</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Создан</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">Действия</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-200">
              {users.map((user) => (
                <>
                  <tr key={user.id} className="hover:bg-gray-50">
                    <td className="px-4 py-3 text-sm text-gray-900">{user.email}</td>
                    <td className="px-4 py-3">
                      <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                        {user.role}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-500">
                      {new Date(user.created_at).toLocaleDateString()}
                    </td>
                    <td className="px-4 py-3 text-right space-x-3">
                      <button
                        onClick={() => setChangePwdUserId(changePwdUserId === user.id ? null : user.id)}
                        className="text-sm text-blue-600 hover:text-blue-800 font-medium"
                      >
                        Сменить пароль
                      </button>
                      <button
                        onClick={() => handleDeleteUser(user.id)}
                        className="text-sm text-red-600 hover:text-red-800 font-medium"
                      >
                        Удалить
                      </button>
                    </td>
                  </tr>
                  {changePwdUserId === user.id && (
                    <tr key={`pwd-${user.id}`}>
                      <td colSpan={4} className="px-4 py-3 bg-gray-50">
                        <div className="flex items-center gap-3 max-w-md">
                          <input
                            type="password"
                            value={changePwdValue}
                            onChange={(e) => setChangePwdValue(e.target.value)}
                            placeholder="Новый пароль (мин. 6 символов)"
                            className="flex-1 px-3 py-1.5 border border-gray-300 rounded-lg text-sm"
                          />
                          <button
                            onClick={() => handleChangePassword(user.id)}
                            className="px-3 py-1.5 bg-blue-600 text-white text-sm rounded-lg hover:bg-blue-700"
                          >
                            Сохранить
                          </button>
                          <button
                            onClick={() => { setChangePwdUserId(null); setChangePwdValue(''); }}
                            className="px-3 py-1.5 text-sm text-gray-600 hover:text-gray-800"
                          >
                            Отмена
                          </button>
                        </div>
                      </td>
                    </tr>
                  )}
                </>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {/* Create user form */}
      <div className="bg-white rounded-xl border border-gray-200 p-5 mb-8">
        <h3 className="text-sm font-semibold text-gray-900 mb-4">Добавить пользователя</h3>
        {userMsg && (
          <div className={`mb-3 p-2 text-xs rounded-lg ${userMsg.includes('создан') ? 'bg-green-50 text-green-700 border border-green-200' : 'bg-red-50 text-red-700 border border-red-200'}`}>
            {userMsg}
          </div>
        )}
        <form onSubmit={handleCreateUser} className="flex items-end gap-3">
          <div className="flex-1">
            <label className="block text-xs font-medium text-gray-500 mb-1">Email</label>
            <input
              type="email"
              value={newEmail}
              onChange={(e) => setNewEmail(e.target.value)}
              className="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="user@example.com"
              required
            />
          </div>
          <div className="flex-1">
            <label className="block text-xs font-medium text-gray-500 mb-1">Пароль</label>
            <input
              type="password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              className="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="Мин. 6 символов"
              minLength={6}
              required
            />
          </div>
          <button
            type="submit"
            disabled={creatingUser}
            className="bg-gray-800 text-white px-4 py-2 rounded-lg text-sm font-medium hover:bg-gray-900 disabled:opacity-50 transition-colors whitespace-nowrap"
          >
            {creatingUser ? 'Создание...' : 'Создать'}
          </button>
        </form>
      </div>

      {/* ========== API Keys ========== */}
      <div className="bg-white rounded-xl border border-gray-200 overflow-hidden mb-6">
        <div className="px-5 py-4 border-b border-gray-200">
          <h2 className="text-lg font-semibold text-gray-900">API Keys</h2>
        </div>

        {loading ? (
          <div className="p-5 text-sm text-gray-500">Loading...</div>
        ) : error ? (
          <div className="p-5 text-sm text-red-600">{error}</div>
        ) : apiKeys.length === 0 ? (
          <div className="p-5 text-sm text-gray-500">No API keys</div>
        ) : (
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Name</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Prefix</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Created</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-200">
              {apiKeys.map((key) => (
                <tr key={key.id} className="hover:bg-gray-50">
                  <td className="px-4 py-3 text-sm text-gray-900">{key.name}</td>
                  <td className="px-4 py-3 text-sm text-gray-500 font-mono">{key.prefix}...</td>
                  <td className="px-4 py-3 text-sm text-gray-500">
                    {new Date(key.created_at).toLocaleDateString()}
                  </td>
                  <td className="px-4 py-3 text-right">
                    <button
                      onClick={() => handleDeleteKey(key.id)}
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

      {/* Created token alert */}
      {createdToken && (
        <div className="mb-6 p-4 bg-green-50 border border-green-200 rounded-xl">
          <p className="text-sm font-medium text-green-800 mb-2">
            API key created successfully. Copy it now — it won't be shown again.
          </p>
          <code className="block bg-white p-3 rounded-lg text-sm font-mono text-gray-900 border border-green-200 break-all">
            {createdToken}
          </code>
        </div>
      )}

      {/* Create key form */}
      <div className="bg-white rounded-xl border border-gray-200 p-5">
        <h3 className="text-sm font-semibold text-gray-900 mb-4">Create API Key</h3>
        <form onSubmit={handleCreateKey} className="flex items-end gap-3">
          <div className="flex-1">
            <label className="block text-xs font-medium text-gray-500 mb-1">Name</label>
            <input
              type="text"
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
              className="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="My API Key"
            />
          </div>
          <button
            type="submit"
            disabled={creating}
            className="bg-gray-800 text-white px-4 py-2 rounded-lg text-sm font-medium hover:bg-gray-900 disabled:opacity-50 transition-colors"
          >
            {creating ? 'Creating...' : 'Create Key'}
          </button>
        </form>
      </div>
    </div>
  );
}
