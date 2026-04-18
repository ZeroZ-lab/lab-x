import { useState, useRef, useEffect } from 'react';
import { ChevronDown, Globe, Settings } from 'lucide-react';
import { Link } from 'react-router-dom';
import { useSpace } from '../context/SpaceContext';

export default function SpaceSelector() {
  const { currentSpace, keys, switchSpace, loading } = useSpace();
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  // Close dropdown on outside click
  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', handler);
    return () => document.removeEventListener('mousedown', handler);
  }, []);

  if (loading) {
    return (
      <div className="space-selector" aria-label="加载空间信息...">
        <Globe size={16} className="space-selector-icon" />
        <span className="space-selector-label">加载中...</span>
      </div>
    );
  }

  return (
    <div className="space-selector" ref={ref}>
      <button
        className="space-selector-trigger"
        onClick={() => setOpen(!open)}
        aria-expanded={open}
        aria-label={`当前空间: ${currentSpace?.name || '未选择'}`}
        aria-haspopup="listbox"
      >
        <Globe size={16} className="space-selector-icon" />
        <span className="space-selector-label">
          {currentSpace?.name || '未选择空间'}
        </span>
        <ChevronDown size={14} className={`space-selector-chevron${open ? ' open' : ''}`} />
      </button>

      {open && (
        <div className="space-selector-dropdown" role="listbox">
          {keys.length === 0 && (
            <div className="space-selector-empty">
              没有配置空间密钥
            </div>
          )}
          {keys.map((entry) => (
            <button
              key={entry.key}
              className={`space-selector-option${entry.key === useSpace().currentKey ? ' active' : ''}`}
              role="option"
              aria-selected={entry.key === useSpace().currentKey}
              onClick={() => {
                switchSpace(entry.key);
                setOpen(false);
              }}
            >
              <span className="space-selector-option-name">{entry.spaceName || entry.spaceSlug}</span>
              {entry.key === useSpace().currentKey && (
                <span className="space-selector-active-dot" />
              )}
            </button>
          ))}
          <div className="space-selector-divider" />
          <Link
            to="/spaces"
            className="space-selector-option space-selector-admin-link"
            onClick={() => setOpen(false)}
          >
            <Settings size={14} />
            <span>管理空间</span>
          </Link>
        </div>
      )}
    </div>
  );
}