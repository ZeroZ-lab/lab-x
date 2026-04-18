import { useState } from 'react';
import { NavLink, Outlet } from 'react-router-dom';
import { Search, Upload, Database, FlaskConical, Menu, X } from 'lucide-react';
import { SpaceProvider } from '../context/SpaceContext';
import SpaceSelector from './SpaceSelector';

export default function Layout() {
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  return (
    <SpaceProvider>
      <div className="app-layout">
        <aside className="sidebar">
          <div className="sidebar-brand">
            <h1>
              <FlaskConical size={20} />
              Lab<span>-X</span>
            </h1>
            <p>AI 知识工程平台</p>
          </div>
          <nav className="sidebar-nav">
            <NavLink
              to="/"
              className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
              end
            >
              <Search size={18} />
              知识查询
            </NavLink>
            <NavLink
              to="/upload"
              className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
            >
              <Upload size={18} />
              文档上传
            </NavLink>
            <NavLink
              to="/atoms"
              className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
            >
              <Database size={18} />
              知识原子
            </NavLink>
          </nav>
        </aside>

        <div className="main-content">
          {/* Top header bar with SpaceSelector */}
          <header className="top-bar">
            <SpaceSelector />
            <button
              className="mobile-nav-toggle"
              onClick={() => setMobileNavOpen(!mobileNavOpen)}
              aria-label="导航菜单"
            >
              {mobileNavOpen ? <X size={20} /> : <Menu size={20} />}
            </button>
          </header>

          {/* Mobile nav overlay */}
          {mobileNavOpen && (
            <div className="mobile-nav-overlay" onClick={() => setMobileNavOpen(false)}>
              <nav className="mobile-nav-panel" onClick={(e) => e.stopPropagation()}>
                <NavLink
                  to="/"
                  className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
                  end
                  onClick={() => setMobileNavOpen(false)}
                >
                  <Search size={18} />
                  知识查询
                </NavLink>
                <NavLink
                  to="/upload"
                  className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
                  onClick={() => setMobileNavOpen(false)}
                >
                  <Upload size={18} />
                  文档上传
                </NavLink>
                <NavLink
                  to="/atoms"
                  className={({ isActive }) => `nav-item${isActive ? ' active' : ''}`}
                  onClick={() => setMobileNavOpen(false)}
                >
                  <Database size={18} />
                  知识原子
                </NavLink>
              </nav>
            </div>
          )}

          <Outlet />
        </div>
      </div>
    </SpaceProvider>
  );
}