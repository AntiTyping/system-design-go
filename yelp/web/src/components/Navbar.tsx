import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import SearchBar from './SearchBar'

export default function Navbar() {
  const { user, logout } = useAuth()

  return (
    <nav className="navbar">
      <div className="navbar-inner">
        <Link to="/" className="navbar-brand">Yelp Clone</Link>
        <div className="navbar-search">
          <SearchBar />
        </div>
        <div className="navbar-auth">
          {user ? (
            <>
              <span className="navbar-user">{user.name}</span>
              <button onClick={logout} className="btn btn-outline">Log Out</button>
            </>
          ) : (
            <>
              <Link to="/login" className="btn btn-outline">Log In</Link>
              <Link to="/register" className="btn btn-primary">Sign Up</Link>
            </>
          )}
        </div>
      </div>
    </nav>
  )
}
