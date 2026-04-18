import { useState, useEffect } from 'react';
import { Copy, Key, Trash2, Plus, Globe, Check } from 'lucide-react';
import {
  adminApi,
  hasAdminKey,
  type Space,
  type APIKeyEntry,
  addStoredKey,
  setCurrentKey,
  type KeyEntry,
} from '../api/client';
import { useSpace } from '../context/SpaceContext';

function generateSlug(name: string): string {
  return name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
}

export default function SpacesPage() {
  const { switchSpace, addKey } = useSpace();
  const [spaces, setSpaces] = useState<Space[]>([]);
  const [selectedSpace, setSelectedSpace] = useState<Space | null>(null);
  const [keys, setKeys] = useState<APIKeyEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Create space form state
  const [showCreate, setShowCreate] = useState(false);
  const [createName, setCreateName] = useState('');
  const [createSlug, setCreateSlug] = useState('');
  const [createDesc, setCreateDesc] = useState('');
  const [creating, setCreating] = useState(false);
  const [slugEdited, setSlugEdited] = useState(false);

  // Create key form state
  const [showCreateKey, setShowCreateKey] = useState(false);
  const [keyName, setKeyName] = useState('');
  const [creatingKey, setCreatingKey] = useState(false);
  const [newlyCreatedKey, setNewlyCreatedKey] = useState('');
  const [copiedKey, setCopiedKey] = useState('');

  // Delete state
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
  const [deleting, setDeleting] = useState(false);

  if (!hasAdminKey()) {
    return (
      <>
        <div className="page-header">
          <h2>空间管理</h2>
          <p>需要管理员密钥才能管理空间</p>
        </div>
        <div className="empty-state">
          <Globe size={48} />
          <h3>未配置管理员密钥</h3>
          <p>请在环境变量中设置 VITE_ADMIN_API_KEY 以启用空间管理</p>
        </div>
      </>
    );
  }

  useEffect(() => {
    fetchSpaces();
  }, []);

  const fetchSpaces = async () => {
    setLoading(true);
    setError('');
    try {
      const list = await adminApi.listSpaces();
      setSpaces(list);
      if (list.length > 0 && !selectedSpace) {
        selectSpace(list[0]);
      }
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  };

  const selectSpace = async (space: Space) => {
    setSelectedSpace(space);
    setShowDeleteConfirm(false);
    setShowCreateKey(false);
    setNewlyCreatedKey('');
    try {
      const spaceKeys = await adminApi.listKeys(space.id);
      setKeys(spaceKeys);
    } catch {
      setKeys([]);
    }
  };

  const handleCreateNameChange = (name: string) => {
    setCreateName(name);
    if (!slugEdited) {
      setCreateSlug(generateSlug(name));
    }
  };

  const handleCreateSpace = async () => {
    if (!createName.trim()) return;
    setCreating(true);
    try {
      const space = await adminApi.createSpace(createName.trim(), createSlug.trim() || undefined, createDesc.trim() || undefined);
      setSpaces(prev => [...prev, space]);
      setShowCreate(false);
      setCreateName('');
      setCreateSlug('');
      setCreateDesc('');
      setSlugEdited(false);
      selectSpace(space);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setCreating(false);
    }
  };

  const handleCreateKey = async () => {
    if (!selectedSpace || !keyName.trim()) return;
    setCreatingKey(true);
    try {
      const result = await adminApi.createKey(selectedSpace.id, keyName.trim());
      setNewlyCreatedKey(result.key);
      setKeys(prev => [...prev, { id: '', name: keyName.trim(), key_prefix: result.key_prefix, created_at: new Date().toISOString() }]);
      setShowCreateKey(false);
      setKeyName('');
    } catch (e: any) {
      setError(e.message);
    } finally {
      setCreatingKey(false);
    }
  };

  const handleCopyKey = (key: string) => {
    navigator.clipboard.writeText(key);
    setCopiedKey(key);
    setTimeout(() => setCopiedKey(''), 2000);
  };

  const handleUseKey = (key: string, spaceName: string, spaceSlug: string) => {
    setCurrentKey(key);
    const entry: KeyEntry = { key, spaceName, spaceSlug, addedAt: new Date().toISOString() };
    addStoredKey(entry);
    addKey(entry);
    switchSpace(key);
  };

  const handleDeleteSpace = async () => {
    if (!selectedSpace) return;
    setDeleting(true);
    try {
      await adminApi.deleteSpace(selectedSpace.id);
      setSpaces(prev => prev.filter(s => s.id !== selectedSpace.id));
      setSelectedSpace(null);
      setKeys([]);
      setShowDeleteConfirm(false);
      if (spaces.length > 1) {
        selectSpace(spaces.find(s => s.id !== selectedSpace.id)!);
      }
    } catch (e: any) {
      setError(e.message);
    } finally {
      setDeleting(false);
    }
  };

  const maskKey = (prefix: string) => {
    return `${prefix}${'••••••••'}`;
  };

  return (
    <>
      <div className="page-header">
        <h2>空间管理</h2>
        <p>创建和管理知识空间，生成空间密钥</p>
      </div>

      {error && (
        <div className="card" style={{ borderColor: 'var(--danger)', marginBottom: 16 }}>
          <p style={{ color: 'var(--danger)', fontSize: 13 }}>{error}</p>
        </div>
      )}

      {loading ? (
        <div className="empty-state">
          <div className="loading-spinner" style={{ width: 32, height: 32 }} />
          <p style={{ marginTop: 12 }}>加载中...</p>
        </div>
      ) : (
        <div className="spaces-layout">
          {/* Left column: Space list */}
          <div className="spaces-list-panel">
            {spaces.map((space) => (
              <button
                key={space.id}
                className={`space-card${selectedSpace?.id === space.id ? ' selected' : ''}`}
                onClick={() => selectSpace(space)}
              >
                <span className="space-card-name">{space.name}</span>
                <span className="space-card-slug">{space.slug}</span>
              </button>
            ))}

            {showCreate ? (
              <div className="space-create-form">
                <div className="input-group">
                  <label>名称</label>
                  <input
                    className="input-field"
                    value={createName}
                    onChange={(e) => handleCreateNameChange(e.target.value)}
                    placeholder="例如: 团队 Alpha"
                  />
                </div>
                <div className="input-group">
                  <label className="label-mono">SLUG</label>
                  <input
                    className="input-field slug-input"
                    value={createSlug}
                    onChange={(e) => { setCreateSlug(e.target.value); setSlugEdited(true); }}
                    placeholder="team-alpha"
                  />
                </div>
                <div className="input-group">
                  <label>描述</label>
                  <input
                    className="input-field"
                    value={createDesc}
                    onChange={(e) => setCreateDesc(e.target.value)}
                    placeholder="可选"
                  />
                </div>
                <div style={{ display: 'flex', gap: 8 }}>
                  <button className="btn btn-primary btn-sm" onClick={handleCreateSpace} disabled={creating || !createName.trim()}>
                    {creating ? '创建中...' : '创建'}
                  </button>
                  <button className="btn btn-secondary btn-sm" onClick={() => { setShowCreate(false); setCreateName(''); setCreateSlug(''); setCreateDesc(''); setSlugEdited(false); }}>
                    取消
                  </button>
                </div>
              </div>
            ) : (
              <button className="btn btn-secondary btn-sm" style={{ width: '100%' }} onClick={() => setShowCreate(true)}>
                <Plus size={14} />
                创建空间
              </button>
            )}
          </div>

          {/* Right column: Space detail */}
          {selectedSpace ? (
            <div className="spaces-detail-panel">
              <div className="spaces-detail-header">
                <h3>{selectedSpace.name}</h3>
                <span className="label-mono">{selectedSpace.slug}</span>
              </div>
              {selectedSpace.description && (
                <p style={{ fontSize: 13, color: 'var(--text-secondary)', marginBottom: 16 }}>
                  {selectedSpace.description}
                </p>
              )}

              {/* API Keys section */}
              <div className="spaces-keys-section">
                <h4 style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 12 }}>
                  <Key size={14} style={{ marginRight: 6 }} />
                  API 密钥
                </h4>

                {keys.map((keyEntry) => (
                  <div key={keyEntry.id || keyEntry.key_prefix} className="key-item">
                    <span className="key-prefix label-mono">{maskKey(keyEntry.key_prefix)}</span>
                    <span className="key-name">{keyEntry.name}</span>
                    {newlyCreatedKey && keyEntry.key_prefix === newlyCreatedKey.slice(0, 8) ? (
                      <div className="key-new-controls">
                        <span className="label-mono" style={{ fontSize: 12, color: 'var(--accent)', wordBreak: 'break-all' }}>
                          {newlyCreatedKey}
                        </span>
                        <button
                          className="btn btn-secondary btn-sm"
                          onClick={() => handleCopyKey(newlyCreatedKey)}
                        >
                          {copiedKey === newlyCreatedKey ? <Check size={12} /> : <Copy size={12} />}
                          {copiedKey === newlyCreatedKey ? '已复制' : '复制'}
                        </button>
                        <button
                          className="btn btn-primary btn-sm"
                          onClick={() => handleUseKey(newlyCreatedKey, selectedSpace.name, selectedSpace.slug)}
                        >
                          使用此密钥
                        </button>
                      </div>
                    ) : (
                      <button
                        className="btn btn-secondary btn-sm"
                        onClick={() => handleUseKey(keyEntry.key_prefix, selectedSpace.name, selectedSpace.slug)}
                        title="注意: 此按钮仅使用密钥前缀作为示例, 完整密钥仅在创建时显示"
                      >
                        使用此空间
                      </button>
                    )}
                  </div>
                ))}

                {showCreateKey ? (
                  <div className="key-create-form" style={{ marginTop: 12 }}>
                    <input
                      className="input-field"
                      value={keyName}
                      onChange={(e) => setKeyName(e.target.value)}
                      placeholder="密钥名称"
                      style={{ marginBottom: 8 }}
                    />
                    <div style={{ display: 'flex', gap: 8 }}>
                      <button className="btn btn-primary btn-sm" onClick={handleCreateKey} disabled={creatingKey || !keyName.trim()}>
                        {creatingKey ? '创建中...' : '创建密钥'}
                      </button>
                      <button className="btn btn-secondary btn-sm" onClick={() => { setShowCreateKey(false); setKeyName(''); }}>
                        取消
                      </button>
                    </div>
                  </div>
                ) : (
                  <button className="btn btn-secondary btn-sm" style={{ marginTop: 12 }} onClick={() => setShowCreateKey(true)}>
                    <Plus size={14} />
                    创建密钥
                  </button>
                )}
              </div>

              {/* Danger zone */}
              <div className="spaces-danger-zone" style={{ marginTop: 32 }}>
                <h4 style={{ fontSize: 13, color: 'var(--danger)', marginBottom: 12 }}>
                  <Trash2 size={14} style={{ marginRight: 6 }} />
                  危险操作
                </h4>
                {showDeleteConfirm ? (
                  <div className="card" style={{ borderColor: 'var(--danger)', background: 'var(--danger-bg)' }}>
                    <p style={{ fontSize: 13, color: 'var(--danger)', marginBottom: 12 }}>
                      删除将清除该空间的所有文档、原子和关系，此操作不可撤销。确认删除空间 "{selectedSpace.name}"？
                    </p>
                    <div style={{ display: 'flex', gap: 8 }}>
                      <button className="btn btn-danger btn-sm" onClick={handleDeleteSpace} disabled={deleting}>
                        {deleting ? '删除中...' : '确认删除'}
                      </button>
                      <button className="btn btn-secondary btn-sm" onClick={() => setShowDeleteConfirm(false)}>
                        取消
                      </button>
                    </div>
                  </div>
                ) : (
                  <button className="btn btn-danger btn-sm" onClick={() => setShowDeleteConfirm(true)}>
                    <Trash2 size={14} />
                    删除空间
                  </button>
                )}
              </div>
            </div>
          ) : (
            <div className="spaces-detail-panel spaces-detail-empty">
              <p style={{ color: 'var(--text-muted)', fontSize: 14 }}>选择左侧空间查看详情</p>
            </div>
          )}
        </div>
      )}
    </>
  );
}