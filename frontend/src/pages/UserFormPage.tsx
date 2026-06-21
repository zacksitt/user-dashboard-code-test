import { useEffect, useState } from 'react';
import { Button, Card, Form, Input, Select, message } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { createUser, getUser, updateUser } from '../api/users';
import { useAuth } from '../hooks/useAuth';
import type { User, UserRole } from '../types';
import {
  emailRules,
  nameRules,
  normalizeEmail,
  normalizeName,
  optionalPasswordRules,
  passwordRules,
} from '../utils/validation';

export function UserFormPage() {
  const { id } = useParams();
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const { user: currentUser } = useAuth();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [editingUser, setEditingUser] = useState<User | null>(null);

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    getUser(id)
      .then((user) => {
        setEditingUser(user);
        form.setFieldsValue({ name: user.name, email: user.email, role: user.role });
      })
      .catch((err) => message.error(err.message))
      .finally(() => setLoading(false));
  }, [id, form]);

  const canPromote =
    isEdit &&
    currentUser?.role === 'SUPERADMIN' &&
    editingUser?.role === 'ADMIN';

  const onFinish = async (values: {
    name: string;
    email: string;
    password?: string;
    role?: UserRole;
  }) => {
    setSubmitting(true);
    try {
      const payload = {
        name: normalizeName(values.name),
        email: normalizeEmail(values.email),
        ...(values.password ? { password: values.password } : {}),
      };

      if (isEdit && id) {
        const updatePayload = {
          ...payload,
          ...(canPromote && values.role === 'SUPERADMIN' ? { role: 'SUPERADMIN' as const } : {}),
        };
        await updateUser(id, updatePayload);
        message.success('User updated');
      } else {
        if (!values.password) {
          message.error('Password is required');
          return;
        }
        await createUser({ ...payload, password: values.password });
        message.success('User created');
      }
      navigate('/users');
    } catch (err) {
      message.error(err instanceof Error ? err.message : 'Save failed');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Card title={isEdit ? 'Edit User' : 'Create User'} loading={loading}>
      <Form form={form} layout="vertical" onFinish={onFinish} style={{ maxWidth: 480 }}>
        <Form.Item label="Name" name="name" rules={nameRules}>
          <Input />
        </Form.Item>
        <Form.Item label="Email" name="email" rules={emailRules}>
          <Input />
        </Form.Item>
        <Form.Item
          label={isEdit ? 'Password (leave blank to keep current)' : 'Password'}
          name="password"
          rules={isEdit ? optionalPasswordRules : passwordRules}
        >
          <Input.Password />
        </Form.Item>
        {canPromote && (
          <Form.Item label="Role" name="role" initialValue="ADMIN">
            <Select
              options={[
                { value: 'ADMIN', label: 'Admin' },
                { value: 'SUPERADMIN', label: 'Super Admin' },
              ]}
            />
          </Form.Item>
        )}
        <Form.Item>
          <Button type="primary" htmlType="submit" loading={submitting} style={{ marginRight: 8 }}>
            Save
          </Button>
          <Button onClick={() => navigate('/users')}>Cancel</Button>
        </Form.Item>
      </Form>
    </Card>
  );
}
