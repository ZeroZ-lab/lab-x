import { useState, useRef, useCallback, useEffect } from 'react';
import { Upload, FileText, Loader2, CheckCircle, XCircle, ArrowRight } from 'lucide-react';
import { Link } from 'react-router-dom';
import { api, type UploadTask } from '../api/client';
import { useSpace } from '../context/SpaceContext';

export default function UploadPage() {
  const { currentKey } = useSpace();
  const [dragOver, setDragOver] = useState(false);
  const [tasks, setTasks] = useState<UploadTask[]>([]);
  const [uploading, setUploading] = useState(false);
  const [uploadError, setUploadError] = useState('');
  const fileRef = useRef<HTMLInputElement>(null);
  const abortRef = useRef<AbortController | null>(null);

  // Re-fetch tasks on space switch (clear old tasks)
  useEffect(() => {
    setTasks([]);
    setUploadError('');
  }, [currentKey]);

  const uploadFile = async (file: File) => {
    setUploading(true);
    setUploadError('');
    try {
      const res = await api.upload(file);
      const task: UploadTask = {
        id: res.task_id,
        filename: file.name,
        status: 'processing',
        atoms_extracted: 0,
        error_message: '',
        warnings: [],
        created_at: new Date().toISOString(),
        completed_at: null,
      };
      setTasks((prev) => [task, ...prev]);
      startPolling(res.task_id);
    } catch (e: any) {
      setUploadError(e.message || '上传失败，请重试');
    } finally {
      setUploading(false);
    }
  };

  const startPolling = (taskId: string) => {
    // Cancel any previous polling
    if (abortRef.current) abortRef.current.abort();
    const controller = new AbortController();
    abortRef.current = controller;

    const poll = async (attempt: number) => {
      if (controller.signal.aborted) return;
      try {
        const task = await api.getTask(taskId);
        if (controller.signal.aborted) return;
        setTasks((prev) =>
          prev.map((t) => (t.id === taskId ? task : t))
        );
        if (task.status !== 'completed' && task.status !== 'failed') {
          setTimeout(() => poll(attempt + 1), 2000);
        }
      } catch (e: any) {
        if (e.name === 'AbortError') return;
        // stop polling on real error
      }
    };
    setTimeout(() => poll(0), 1500);
  };

  // Cleanup polling on unmount
  useEffect(() => {
    return () => {
      if (abortRef.current) abortRef.current.abort();
    };
  }, []);

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      setDragOver(false);
      setUploadError('');
      const file = e.dataTransfer.files[0];
      if (file && (file.name.endsWith('.md') || file.name.endsWith('.txt'))) {
        uploadFile(file);
      } else {
        setUploadError('仅支持 .md 和 .txt 文件');
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [uploading]
  );

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) uploadFile(file);
    e.target.value = '';
  };

  const statusIcon = (status: string) => {
    switch (status) {
      case 'completed':
        return <CheckCircle size={16} style={{ color: 'var(--accent)' }} />;
      case 'failed':
        return <XCircle size={16} style={{ color: 'var(--danger)' }} />;
      default:
        return <Loader2 size={16} className="loading-spinner" />;
    }
  };

  const statusClass = (status: string) => {
    if (status === 'completed') return 'completed';
    if (status === 'failed') return 'failed';
    return 'processing';
  };

  return (
    <>
      <div className="page-header">
        <h2>文档上传</h2>
        <p>上传 Markdown 或文本文件，自动提取知识原子</p>
      </div>

      <div
        className={`upload-zone${dragOver ? ' drag-over' : ''}`}
        onDragOver={(e) => {
          e.preventDefault();
          setDragOver(true);
        }}
        onDragLeave={() => setDragOver(false)}
        onDrop={handleDrop}
        onClick={() => fileRef.current?.click()}
      >
        <Upload size={40} style={{ color: 'var(--text-muted)', marginBottom: 12 }} />
        <p>拖拽文件到此处，或点击选择</p>
        <p className="hint">支持 .md 和 .txt 文件，最大 10MB</p>
        <input
          ref={fileRef}
          type="file"
          accept=".md,.txt"
          style={{ display: 'none' }}
          onChange={handleFileSelect}
        />
      </div>

      {uploadError && (
        <div className="card" style={{ borderColor: 'var(--danger)', marginTop: 16 }}>
          <p style={{ color: 'var(--danger)', fontSize: 13 }}>{uploadError}</p>
        </div>
      )}

      {uploading && (
        <div style={{ marginTop: 16, display: 'flex', alignItems: 'center', gap: 8 }}>
          <Loader2 size={16} className="loading-spinner" />
          <span style={{ fontSize: 13, color: 'var(--text-secondary)' }}>上传中...</span>
        </div>
      )}

      {tasks.length > 0 && (
        <div style={{ marginTop: 24 }}>
          <h3 style={{ fontSize: 14, color: 'var(--text-secondary)', marginBottom: 12 }}>
            上传记录
          </h3>
          {tasks.map((task) => (
            <div key={task.id} className="task-item">
              <div className="task-info">
                {statusIcon(task.status)}
                <FileText size={16} style={{ color: 'var(--text-muted)' }} />
                <span className="task-filename">{task.filename}</span>
                {task.status === 'completed' && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                    <span style={{ fontSize: 12, color: 'var(--accent)' }}>
                      {task.atoms_extracted} 个原子
                    </span>
                    {task.warnings?.map((warning, idx) => (
                      <span key={idx} style={{ fontSize: 12, color: 'var(--warning)' }}>
                        {warning}
                      </span>
                    ))}
                  </div>
                )}
                {task.status === 'failed' && (
                  <span style={{ fontSize: 12, color: 'var(--danger)' }}>
                    {task.error_message}
                  </span>
                )}
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                {task.status === 'completed' && (
                  <Link
                    to="/"
                    className="btn btn-primary"
                    style={{ fontSize: 12, padding: '4px 10px', textDecoration: 'none' }}
                  >
                    去查询 <ArrowRight size={12} />
                  </Link>
                )}
                <span className={`task-status ${statusClass(task.status)}`}>
                  {task.status === 'completed' ? '完成' :
                   task.status === 'failed' ? '失败' :
                   task.status === 'extracting' ? '提取中' : '处理中'}
                </span>
              </div>
            </div>
          ))}
        </div>
      )}
    </>
  );
}