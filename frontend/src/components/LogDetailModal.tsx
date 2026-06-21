import { Descriptions, Modal, Spin, Typography } from 'antd';
import dayjs from 'dayjs';
import { useEffect, useState } from 'react';
import { getLog } from '../api/logs';
import type { AuditLog } from '../types';

interface LogDetailModalProps {
  logId: string | null;
  open: boolean;
  onClose: () => void;
  initialLog?: AuditLog | null;
}

function formatJson(value: unknown): string {
  if (value === undefined || value === null) {
    return '—';
  }
  return JSON.stringify(value, null, 2);
}

export function LogDetailModal({ logId, open, onClose, initialLog }: LogDetailModalProps) {
  const [log, setLog] = useState<AuditLog | null>(initialLog ?? null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!open || !logId) {
      return;
    }
    if (initialLog && initialLog.id === logId) {
      setLog(initialLog);
      return;
    }

    setLoading(true);
    getLog(logId)
      .then(setLog)
      .catch(() => setLog(null))
      .finally(() => setLoading(false));
  }, [open, logId, initialLog]);

  return (
    <Modal
      title="Audit Log Detail"
      open={open}
      onCancel={onClose}
      footer={null}
      width={720}
      destroyOnClose
    >
      {loading ? (
        <Spin />
      ) : log ? (
        <>
          <Descriptions column={1} bordered size="small" style={{ marginBottom: 16 }}>
            <Descriptions.Item label="ID">{log.id}</Descriptions.Item>
            <Descriptions.Item label="Event">{log.event}</Descriptions.Item>
            <Descriptions.Item label="Actor user ID">{log.user_id}</Descriptions.Item>
            <Descriptions.Item label="Target user ID">
              {log.data.target_user_id ?? '—'}
            </Descriptions.Item>
            <Descriptions.Item label="Target email">
              {log.data.target_email ?? '—'}
            </Descriptions.Item>
            <Descriptions.Item label="Created at">
              {dayjs(log.created_at).format('YYYY-MM-DD HH:mm:ss')}
            </Descriptions.Item>
          </Descriptions>
          <Typography.Text strong>Changes</Typography.Text>
          <pre style={{ background: '#f5f5f5', padding: 12, overflow: 'auto' }}>
            {formatJson(log.data.changes)}
          </pre>
          <Typography.Text strong>Snapshot</Typography.Text>
          <pre style={{ background: '#f5f5f5', padding: 12, overflow: 'auto' }}>
            {formatJson(log.data.snapshot)}
          </pre>
        </>
      ) : (
        <Typography.Text type="secondary">Log not found.</Typography.Text>
      )}
    </Modal>
  );
}
