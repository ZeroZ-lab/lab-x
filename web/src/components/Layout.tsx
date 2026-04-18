import { NavLink, Outlet } from 'react-router-dom';
import { Search, Upload, Database, FlaskConical } from 'lucide-react';

export default function Layout() {
  return (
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
      <main className="main-content">
        <Outlet />
      </main>
    </div>
  );
}
