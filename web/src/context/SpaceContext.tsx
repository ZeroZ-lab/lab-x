import { createContext, useContext, useState, useEffect, useCallback, type ReactNode } from 'react';
import {
  api,
  type Space,
  type SpaceInfo,
  type KeyEntry,
  getStoredKeys,
  addStoredKey,
  removeStoredKey,
  setCurrentKey,
  getCurrentKey,
} from '../api/client';

interface SpaceContextValue {
  currentKey: string;
  currentSpace: Space | null;
  keys: KeyEntry[];
  switchSpace: (key: string) => void;
  addKey: (entry: KeyEntry) => void;
  removeKey: (key: string) => void;
  loading: boolean;
  error: string;
}

const SpaceContext = createContext<SpaceContextValue | null>(null);

export function useSpace(): SpaceContextValue {
  const ctx = useContext(SpaceContext);
  if (!ctx) throw new Error('useSpace must be used within SpaceProvider');
  return ctx;
}

export function SpaceProvider({ children }: { children: ReactNode }) {
  const [currentKey, setCurrentKeyState] = useState(getCurrentKey());
  const [currentSpace, setCurrentSpace] = useState<Space | null>(null);
  const [keys, setKeys] = useState<KeyEntry[]>(getStoredKeys());
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Fetch space info when key changes
  useEffect(() => {
    if (!currentKey) {
      setCurrentSpace(null);
      return;
    }
    setLoading(true);
    setError('');
    api.getSpaceInfo()
      .then((info: SpaceInfo) => {
        setCurrentSpace(info.space);
        // Update the key entry cache with space metadata
        setKeys(prev => prev.map(k =>
          k.key === currentKey
            ? { ...k, spaceName: info.space.name, spaceSlug: info.space.slug }
            : k
        ));
      })
      .catch((e: Error) => {
        setError(e.message);
        setCurrentSpace(null);
      })
      .finally(() => setLoading(false));
  }, [currentKey]);

  const switchSpace = useCallback((key: string) => {
    setCurrentKey(key);
    setCurrentKeyState(key);
  }, []);

  const addKey = useCallback((entry: KeyEntry) => {
    addStoredKey(entry);
    setKeys(getStoredKeys());
  }, []);

  const removeKey = useCallback((key: string) => {
    removeStoredKey(key);
    setKeys(getStoredKeys());
    // If removing current key, clear space context
    if (key === currentKey) {
      setCurrentKey('');
      setCurrentKeyState('');
      setCurrentSpace(null);
    }
  }, [currentKey]);

  return (
    <SpaceContext.Provider value={{
      currentKey,
      currentSpace,
      keys,
      switchSpace,
      addKey,
      removeKey,
      loading,
      error,
    }}>
      {children}
    </SpaceContext.Provider>
  );
}