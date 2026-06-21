import { useEffect, useRef, useState } from 'react';
import { Button, Input, Select, Space, Table, Tag, Typography, message } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { EyeOutlined, SearchOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { listLogs } from '../api/logs';
import { LogDetailModal } from '../components/LogDetailModal';
import type { AuditLog } from '../types';

const EVENT_OPTIONS = [
  { value: '', label: 'All events' },
  { value: 'USER_CREATED', label: 'USER_CREATED' },
  { value: 'USER_UPDATED', label: 'USER_UPDATED' },
  { value: 'USER_DELETED', label: 'USER_DELETED' },
];

function formatShortId(id: string): string {
  if (id.length <= 12) {
    return id;
  }
  return `${id.slice(0, 4)}.....${id.slice(-4)}`;
}

function eventColor(event: string): string {
  switch (event) {
    case 'USER_CREATED':
      return 'green';
    case 'USER_UPDATED':
      return 'blue';
    case 'USER_DELETED':
      return 'red';
    default:
      return 'default';
  }
}

export function LogListPage() {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [loading, setLoading] = useState(false);
  const [eventFilter, setEventFilter] = useState('');
  const [appliedEvent, setAppliedEvent] = useState('');
  const [search, setSearch] = useState('');
  const [appliedSearch, setAppliedSearch] = useState('');
  const [selectedLog, setSelectedLog] = useState<AuditLog | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const requestIdRef = useRef(0);

  useEffect(() => {
    const requestId = ++requestIdRef.current;

    async function loadLogs() {
      setLoading(true);
      try {
        const data = await listLogs({
          page,
          limit: pageSize,
          event: appliedEvent || undefined,
          search: appliedSearch || undefined,
        });
        if (requestId !== requestIdRef.current) {
          return;
        }
        setLogs(data.items);
        setTotal(data.total);
        setPage(data.page);
        setPageSize(data.limit);
      } catch (err) {
        if (requestId !== requestIdRef.current) {
          return;
        }
        message.error(err instanceof Error ? err.message : 'Failed to load logs');
      } finally {
        if (requestId === requestIdRef.current) {
          setLoading(false);
        }
      }
    }

    void loadLogs();
  }, [page, pageSize, appliedEvent, appliedSearch]);

  const handlePaginationChange = (nextPage: number, nextPageSize: number) => {
    setPage(nextPage);
    setPageSize(nextPageSize);
  };

  const handleSearch = () => {
    setAppliedSearch(search.trim());
    setAppliedEvent(eventFilter);
    setPage(1);
  };

  const handleReset = () => {
    setSearch('');
    setEventFilter('');
    setAppliedSearch('');
    setAppliedEvent('');
    setPage(1);
  };

  const openDetail = (log: AuditLog) => {
    setSelectedLog(log);
    setModalOpen(true);
  };

  const columns: ColumnsType<AuditLog> = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      render: (id: string) => (
        <Typography.Text copyable={{ text: id, tooltips: ['Copy ID', 'Copied'] }} style={{ fontFamily: 'monospace' }}>
          {formatShortId(id)}
        </Typography.Text>
      ),
    },
    {
      title: 'Event',
      dataIndex: 'event',
      key: 'event',
      render: (event: string) => <Tag color={eventColor(event)}>{event}</Tag>,
    },
    {
      title: 'Actor',
      dataIndex: 'user_id',
      key: 'user_id',
      render: (id: string) => (
        <Typography.Text style={{ fontFamily: 'monospace' }}>{formatShortId(id)}</Typography.Text>
      ),
    },
    {
      title: 'Target',
      key: 'target',
      render: (_, record) => record.data.target_email ?? record.data.target_user_id ?? '—',
    },
    {
      title: 'Created at',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (v: string) => dayjs(v).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) => (
        <Button icon={<EyeOutlined />} size="small" onClick={() => openDetail(record)}>
          View
        </Button>
      ),
    },
  ];

  return (
    <div>
      <div style={{ marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>Audit Logs</h2>
        <Typography.Text type="secondary">
          {loading ? 'Loading…' : `${total} log${total === 1 ? '' : 's'} total`}
        </Typography.Text>
      </div>

      <Space wrap style={{ marginBottom: 16 }} size="middle">
        <Select
          value={eventFilter}
          onChange={setEventFilter}
          options={EVENT_OPTIONS}
          style={{ width: 180 }}
        />
        <Input
          placeholder="Search actor, target ID, or email"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          onPressEnter={handleSearch}
          style={{ width: 320 }}
          allowClear
        />
        <Button type="primary" icon={<SearchOutlined />} onClick={handleSearch}>
          Search
        </Button>
        <Button onClick={handleReset}>Reset</Button>
      </Space>

      <Table
        rowKey="id"
        columns={columns}
        dataSource={logs}
        loading={loading}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: {
            getPopupContainer: (trigger) => trigger.parentElement ?? document.body,
          },
          pageSizeOptions: [10, 20, 50, 100],
          showTotal: (count) => `${count} logs`,
          onChange: handlePaginationChange,
        }}
      />

      <LogDetailModal
        logId={selectedLog?.id ?? null}
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        initialLog={selectedLog}
      />
    </div>
  );
}
