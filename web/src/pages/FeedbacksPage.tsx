import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api, qk } from '../api';
import { fmtTime } from '../components/common';

const KIND_LABELS: Record<string, string> = {
  label_edit: '改标签',
  issue_close: '手动关闭',
  run_cancel: '取消 Run',
  telegram_cmd: 'Telegram 命令',
  notify_open: '通知打开',
};

function kindLabel(k: string) {
  return KIND_LABELS[k] || k;
}

function payloadText(p: unknown): string {
  try {
    const o = typeof p === 'string' ? JSON.parse(p) : p;
    return Object.entries(o || {})
      .map(([k, v]) => `${k}=${typeof v === 'object' ? JSON.stringify(v) : String(v)}`)
      .join(' · ');
  } catch {
    return String(p);
  }
}

export function FeedbacksPage() {
  const [kind, setKind] = useState('');
  const [projectId, setProjectId] = useState(0);
  const projectsQ = useQuery({ queryKey: qk.projects, queryFn: api.projects });
  const fbQ = useQuery({
    queryKey: ['feedbacks', projectId, kind],
    queryFn: () => api.feedbacks(projectId, kind, 100, 0),
  });
  const items = fbQ.data?.items ?? [];
  return (
    <div className="page" style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
      <h2 style={{ margin: 0 }}>反馈记录</h2>
      <p className="small dim" style={{ margin: 0 }}>
        人工干预系统行为的台账（改标签 / 手动关闭 / 取消 Run / 遥控命令）。自动同步与自动预开发不产生记录；这是自进化的输入。
      </p>
      <div className="row" style={{ gap: 10, flexWrap: 'wrap' }}>
        <select className="sm" value={projectId} onChange={(e) => setProjectId(Number(e.target.value))}>
          <option value={0}>全部项目</option>
          {(projectsQ.data ?? []).map((p) => (
            <option key={p.id} value={p.id}>{p.name}</option>
          ))}
        </select>
        <select className="sm" value={kind} onChange={(e) => setKind(e.target.value)}>
          <option value="">全部类型</option>
          {Object.entries(KIND_LABELS).map(([k, label]) => (
            <option key={k} value={k}>{label}</option>
          ))}
        </select>
        <span className="small dim">共 {fbQ.data?.total ?? 0} 条</span>
      </div>
      <div className="card" style={{ overflow: 'auto' }}>
        {fbQ.isLoading ? (
          <div className="dim small" style={{ padding: 14 }}>加载中…</div>
        ) : items.length === 0 ? (
          <div className="empty">暂无反馈记录</div>
        ) : (
          <table className="table" style={{ width: '100%', fontSize: 12 }}>
            <thead>
              <tr>
                <th style={{ textAlign: 'left' }}>类型</th>
                <th style={{ textAlign: 'left' }}>项目</th>
                <th style={{ textAlign: 'left' }}>内容</th>
                <th style={{ textAlign: 'left' }}>操作者</th>
                <th style={{ textAlign: 'left' }}>时间</th>
              </tr>
            </thead>
            <tbody>
              {items.map((f) => {
                const proj = (projectsQ.data ?? []).find((p) => p.id === f.projectId);
                return (
                  <tr key={f.id}>
                    <td>{kindLabel(f.kind)}</td>
                    <td>{proj?.name ?? f.projectId}</td>
                    <td className="mono small">{payloadText(f.payload) || '-'}</td>
                    <td className="small dim">{f.actor || '-'}</td>
                    <td className="small dim">{fmtTime(f.createdAt)}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
