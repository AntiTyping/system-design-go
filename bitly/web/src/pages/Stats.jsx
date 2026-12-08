import { useState, useEffect } from 'react';
import { useParams, Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../hooks/useAuth';
import { api } from '../api';

export default function Stats() {
  const { id } = useParams();
  const { user } = useAuth();
  const navigate = useNavigate();
  const [url, setUrl] = useState(null);
  const [clicks, setClicks] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!user) { navigate('/login'); return; }
  }, [user, navigate]);

  useEffect(() => {
    async function fetch() {
      setLoading(true);
      try {
        const [urlData, statsData] = await Promise.all([
          api.getUrl(id),
          api.getStats(id, page),
        ]);
        setUrl(urlData);
        setClicks(statsData.clicks || []);
        setTotal(statsData.total || 0);
      } catch (err) {
        setError(err.message);
      } finally {
        setLoading(false);
      }
    }
    fetch();
  }, [id, page]);

  const totalPages = Math.ceil(total / 20);

  if (!user) return null;

  if (loading) return <div className="loading">Loading…</div>;
  if (error) return <div className="alert alert-error">{error}</div>;
  if (!url) return <div className="alert alert-error">URL not found</div>;

  const shortUrl = `${window.location.origin}/${url.short_code}`;

  return (
    <div className="stats-page">
      <Link to="/" className="back-link">← Back to dashboard</Link>

      <div className="stats-header">
        <h1>Link Analytics</h1>
        <div className="stats-url">
          <a href={shortUrl} target="_blank" rel="noopener noreferrer" className="stats-short">
            {shortUrl}
          </a>
          <span className="stats-arrow">→</span>
          <span className="stats-original" title={url.original_url}>{url.original_url}</span>
        </div>
      </div>

      <div className="stats-cards">
        <div className="stat-card">
          <span className="stat-value">{url.click_count}</span>
          <span className="stat-label">Total clicks</span>
        </div>
        <div className="stat-card">
          <span className="stat-value">{new Date(url.created_at).toLocaleDateString()}</span>
          <span className="stat-label">Created</span>
        </div>
        <div className="stat-card">
          <span className="stat-value">{url.expires_at ? new Date(url.expires_at).toLocaleDateString() : 'Never'}</span>
          <span className="stat-label">Expires</span>
        </div>
      </div>

      <h2>Recent Clicks</h2>
      {clicks.length === 0 ? (
        <p className="empty-state">No clicks yet. Share your link to start tracking.</p>
      ) : (
        <>
          <div className="clicks-table-wrap">
            <table className="clicks-table">
              <thead>
                <tr>
                  <th>Time</th>
                  <th>IP Address</th>
                  <th>Referrer</th>
                  <th>User Agent</th>
                </tr>
              </thead>
              <tbody>
                {clicks.map(c => (
                  <tr key={c.id}>
                    <td>{new Date(c.created_at).toLocaleString()}</td>
                    <td><code>{c.ip_address}</code></td>
                    <td className="cell-truncate">{c.referrer || '—'}</td>
                    <td className="cell-truncate">{c.user_agent || '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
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
