import { useEffect, useRef, useState } from 'react';
import { Button, Input, Modal, Space, Table, Tag, Typography, message } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { EditOutlined, DeleteOutlined, PlusOutlined, SearchOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { Link } from 'react-router-dom';
import { deleteUser, listUsers } from '../api/users';
import type { User } from '../types';

function formatShortId(id: string): string {
  if (id.length <= 12) {
    return id;
  }
  return `${id.slice(0, 4)}.....${id.slice(-4)}`;
}

export function UserListPage() {
  const [users, setUsers] = useState<User[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');
  const [appliedSearch, setAppliedSearch] = useState('');
  const [reloadToken, setReloadToken] = useState(0);
  const requestIdRef = useRef(0);

  useEffect(() => {
    const requestId = ++requestIdRef.current;

    async function loadUsers() {
      setLoading(true);
      try {
        const data = await listUsers({
          page,
          limit: pageSize,
          search: appliedSearch || undefined,
        });
        if (requestId !== requestIdRef.current) {
          return;
        }
        setUsers(data.items);
        setTotal(data.total);
        setPage(data.page);
        setPageSize(data.limit);
      } catch (err) {
        if (requestId !== requestIdRef.current) {
          return;
        }
        message.error(err instanceof Error ? err.message : 'Failed to load users');
      } finally {
        if (requestId === requestIdRef.current) {
          setLoading(false);
        }
      }
    }

    void loadUsers();
  }, [page, pageSize, appliedSearch, reloadToken]);

  const handlePaginationChange = (nextPage: number, nextPageSize: number) => {
    setPage(nextPage);
    setPageSize(nextPageSize);
  };

  const handleSearch = () => {
    setAppliedSearch(search.trim());
    setPage(1);
  };

  const handleReset = () => {
    setSearch('');
    setAppliedSearch('');
    setPage(1);
  };

  const handleDelete = (user: User) => {
    Modal.confirm({
      title: 'Delete user',
      content: `Are you sure you want to delete ${user.name}?`,
      okText: 'Delete',
      okType: 'danger',
      onOk: async () => {
        try {
          await deleteUser(user.id);
          message.success('User deleted');
          setReloadToken((token) => token + 1);
        } catch (err) {
          message.error(err instanceof Error ? err.message : 'Delete failed');
        }
      },
    });
  };

  const columns: ColumnsType<User> = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      render: (id: string) => (
        <Typography.Text
          copyable={{ text: id, tooltips: ['Copy ID', 'Copied'] }}
          style={{ fontFamily: 'monospace' }}
        >
          {formatShortId(id)}
        </Typography.Text>
      ),
    },
    { title: 'Name', dataIndex: 'name', key: 'name' },
    { title: 'Email', dataIndex: 'email', key: 'email' },
    {
      title: 'Role',
      dataIndex: 'role',
      key: 'role',
      render: (role: string) => (
        <Tag color={role === 'SUPERADMIN' ? 'gold' : 'blue'}>{role}</Tag>
      ),
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={status === 'ACTIVE' ? 'green' : 'red'}>{status}</Tag>
      ),
    },
    {
      title: 'Created at',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (v: string) => dayjs(v).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: 'Updated at',
      dataIndex: 'updated_at',
      key: 'updated_at',
      render: (v: string) => dayjs(v).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) =>
        record.status === 'ACTIVE' ? (
          <Space>
            <Link to={`/users/${record.id}/edit`}>
              <Button icon={<EditOutlined />} size="small">
                Edit
              </Button>
            </Link>
            <Button
              icon={<DeleteOutlined />}
              size="small"
              danger
              onClick={() => handleDelete(record)}
            >
              Delete
            </Button>
          </Space>
        ) : null,
    },
  ];

  return (
    <div>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <h2 style={{ margin: 0 }}>Users</h2>
          <Typography.Text type="secondary">
            {loading ? 'Loading…' : `${total} user${total === 1 ? '' : 's'} total`}
          </Typography.Text>
        </div>
        <Link to="/users/new">
          <Button type="primary" icon={<PlusOutlined />}>
            Create User
          </Button>
        </Link>
      </div>

      <Space wrap style={{ marginBottom: 16 }} size="middle">
        <Input
          placeholder="Search by name, email, or ID"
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
        dataSource={users}
        loading={loading}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: {
            getPopupContainer: (trigger) => trigger.parentElement ?? document.body,
          },
          pageSizeOptions: [10, 20, 50, 100],
          showTotal: (count) => `${count} users`,
          onChange: handlePaginationChange,
        }}
      />
    </div>
  );
}
