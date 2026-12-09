import { useState, useEffect, useCallback } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../hooks/useAuth';
import { api } from '../api';

export default function Dashboard() {
  const { user } = useAuth();
  const navigate = useNavigate();
  const [urls, setUrls] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [newUrl, setNewUrl] = useState('');
  const [customAlias, setCustomAlias] = useState('');
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState('');
  const [copied, setCopied] = useState(null);

  useEffect(() => {
    if (!user) { navigate('/login'); return; }
  }, [user, navigate]);

  const fetchUrls = useCallback(async () => {
    setLoading(true);
    try {
      const data = await api.listUrls(page);
      setUrls(data.urls || []);
      setTotal(data.total || 0);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, [page]);

  useEffect(() => { fetchUrls(); }, [fetchUrls]);

  const handleCreate = async (e) => {
    e.preventDefault();
    setError('');
    setCreating(true);
    try {
      await api.createUrl(newUrl, customAlias || undefined);
      setNewUrl('');
      setCustomAlias('');
      setPage(1);
      await fetchUrls();
    } catch (err) {
      setError(err.message);
    } finally {
      setCreating(false);
    }
  };

  const handleDelete = async (id) => {
    if (!confirm('Delete this URL? This cannot be undone.')) return;
    try {
      await api.deleteUrl(id);
      await fetchUrls();
    } catch (err) {
      setError(err.message);
    }
  };

  const shortUrl = (code) => `${window.location.origin}/${code}`;

  const handleCopy = async (code) => {
    try {
      await navigator.clipboard.writeText(shortUrl(code));
      setCopied(code);
      setTimeout(() => setCopied(null), 2000);
    } catch {}
  };

  const totalPages = Math.ceil(total / 20);

  if (!user) return null;

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>Your URLs</h1>
        <span className="url-count">{total} total</span>
      </div>

      <form className="create-form" onSubmit={handleCreate}>
        <input
          type="url"
          value={newUrl}
          onChange={e => setNewUrl(e.target.value)}
          placeholder="Paste a long URL here…"
          required
          className="create-input"
        />
        <input
          type="text"
          value={customAlias}
          onChange={e => setCustomAlias(e.target.value)}
          placeholder="Custom alias (optional)"
          pattern="[a-zA-Z0-9]{3,10}"
          title="3-10 alphanumeric characters"
          className="alias-input"
        />
        <button type="submit" className="btn btn-primary" disabled={creating}>
          {creating ? 'Shortening…' : 'Shorten'}
        </button>
      </form>

      {error && <div className="alert alert-error">{error}</div>}

      {loading ? (
        <div className="loading">Loading…</div>
      ) : urls.length === 0 ? (
        <div className="empty-state">
          <p>No URLs yet. Paste a link above to get started.</p>
        </div>
      ) : (
        <>
          <div className="url-list">
            {urls.map(u => (
              <div key={u.id} className="url-card">
                <div className="url-card-main">
                  <div className="url-short">
                    <a href={shortUrl(u.short_code)} target="_blank" rel="noopener noreferrer">
                      {shortUrl(u.short_code)}
                    </a>
                    <button className="btn-icon" onClick={() => handleCopy(u.short_code)}
                      title="Copy to clipboard">
                      {copied === u.short_code ? '✓' : '⎘'}
                    </button>
                  </div>
                  <div className="url-original" title={u.original_url}>
                    {u.original_url}
                  </div>
                </div>
                <div className="url-card-meta">
                  <Link to={`/urls/${u.id}/stats`} className="url-clicks">
                    {u.click_count} click{u.click_count !== 1 ? 's' : ''}
                  </Link>
                  <span className="url-date">
                    {new Date(u.created_at).toLocaleDateString()}
                  </span>
                  <button className="btn btn-ghost btn-sm btn-danger" onClick={() => handleDelete(u.id)}>
                    Delete
                  </button>
                </div>
              </div>
            ))}
          </div>

          {totalPages > 1 && (
            <div className="pagination">
              <button className="btn btn-ghost btn-sm" disabled={page <= 1}
                onClick={() => setPage(p => p - 1)}>← Prev</button>
              <span className="page-info">Page {page} of {totalPages}</span>
              <button className="btn btn-ghost btn-sm" disabled={page >= totalPages}
                onClick={() => setPage(p => p + 1)}>Next →</button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
