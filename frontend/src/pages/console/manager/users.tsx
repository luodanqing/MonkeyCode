import { useEffect, useState } from "react";
import { apiRequest } from "@/utils/requestUtils";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";

interface User {
  id: string;
  name: string;
  email: string;
  avatar_url: string;
  role: string;
  status: string;
  is_blocked: boolean;
  created_at: string;
}

interface Role {
  id: string;
  name: string;
  description: string;
  permissions: string[];
}

export default function UserManagement() {
  const [users, setUsers] = useState<User[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [total, setTotal] = useState(0);
  const [keyword, setKeyword] = useState("");
  const [selectedUser, setSelectedUser] = useState<User | null>(null);
  const [userRoles, setUserRoles] = useState<Role[]>([]);
  const [dialogOpen, setDialogOpen] = useState(false);

  const fetchUsers = async () => {
    setLoading(true);
    await apiRequest('v1AdminUsersList', { page, page_size: pageSize, keyword }, [], (resp: any) => {
      if (resp.code === 0) {
        setUsers(resp.data?.users || []);
        setTotal(resp.data?.total || 0);
      } else {
        toast.error(resp.message || "获取用户列表失败");
      }
      setLoading(false);
    });
  };

  const fetchRoles = async () => {
    await apiRequest('v1AdminRolesList', {}, [], (resp: any) => {
      if (resp.code === 0) {
        setRoles(resp.data || []);
      } else {
        toast.error(resp.message || "获取角色列表失败");
      }
    });
  };

  const fetchUserRoles = async (userId: string) => {
    await apiRequest('v1AdminUsersGet', { id: userId }, [], (resp: any) => {
      if (resp.code === 0) {
        setUserRoles(resp.data?.roles || []);
      }
    });
  };

  useEffect(() => {
    fetchUsers();
    fetchRoles();
  }, [page, pageSize]);

  const handleBlockUser = async (userId: string, block: boolean) => {
    const action = block ? "block" : "unblock";
    await apiRequest(`v1AdminUsers${action}`, { id: userId }, [], (resp: any) => {
      if (resp.code === 0) {
        toast.success(block ? "用户已禁用" : "用户已启用");
        fetchUsers();
      } else {
        toast.error(resp.message || "操作失败");
      }
    });
  };

  const handleResetPassword = async (userId: string) => {
    await apiRequest('v1AdminUsersResetPassword', { id: userId }, [], (resp: any) => {
      if (resp.code === 0) {
        toast.success(`密码已重置为: ${resp.data?.password || "123456"}`);
      } else {
        toast.error(resp.message || "重置密码失败");
      }
    });
  };

  const handleAssignRoles = async (userId: string, roleIds: string[]) => {
    await apiRequest('v1AdminUsersRoles', { id: userId, role_ids: roleIds }, [], (resp: any) => {
      if (resp.code === 0) {
        toast.success("角色分配成功");
        setDialogOpen(false);
        fetchUsers();
      } else {
        toast.error(resp.message || "角色分配失败");
      }
    });
  };

  const openRoleDialog = (user: User) => {
    setSelectedUser(user);
    fetchUserRoles(user.id);
    setDialogOpen(true);
  };

  return (
    <div className="flex flex-col gap-4 w-full">
      <div className="flex items-center gap-4">
        <Input
          placeholder="搜索用户名或邮箱..."
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          className="w-64"
        />
        <Button onClick={() => fetchUsers()}>搜索</Button>
      </div>

      <div className="rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>ID</TableHead>
              <TableHead>用户名</TableHead>
              <TableHead>邮箱</TableHead>
              <TableHead>状态</TableHead>
              <TableHead>角色</TableHead>
              <TableHead>创建时间</TableHead>
              <TableHead>操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {loading ? (
              <TableRow>
                <TableCell colSpan={7} className="text-center">加载中...</TableCell>
              </TableRow>
            ) : users.length === 0 ? (
              <TableRow>
                <TableCell colSpan={7} className="text-center">暂无数据</TableCell>
              </TableRow>
            ) : (
              users.map((user) => (
                <TableRow key={user.id}>
                  <TableCell className="font-mono text-xs">{user.id.slice(0, 8)}...</TableCell>
                  <TableCell>{user.name}</TableCell>
                  <TableCell>{user.email}</TableCell>
                  <TableCell>
                    <Badge variant={user.is_blocked ? "destructive" : "default"}>
                      {user.is_blocked ? "已禁用" : "正常"}
                    </Badge>
                  </TableCell>
                  <TableCell>{user.role}</TableCell>
                  <TableCell>{new Date(user.created_at).toLocaleDateString()}</TableCell>
                  <TableCell>
                    <div className="flex gap-2">
                      <Button variant="outline" size="sm" onClick={() => openRoleDialog(user)}>
                        分配角色
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleBlockUser(user.id, !user.is_blocked)}
                      >
                        {user.is_blocked ? "启用" : "禁用"}
                      </Button>
                      <Button variant="outline" size="sm" onClick={() => handleResetPassword(user.id)}>
                        重置密码
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <div className="flex items-center justify-between">
        <span className="text-sm text-muted-foreground">
          共 {total} 条记录，第 {page} / {Math.ceil(total / pageSize)} 页
        </span>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={() => setPage(p => Math.max(1, p - 1))} disabled={page === 1}>
            上一页
          </Button>
          <Button variant="outline" size="sm" onClick={() => setPage(p => p + 1)} disabled={page * pageSize >= total}>
            下一页
          </Button>
        </div>
      </div>

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>为 {selectedUser?.name} 分配角色</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label>当前角色</Label>
              <div className="flex gap-2 flex-wrap">
                {userRoles.map((role) => (
                  <Badge key={role.id} variant="secondary">{role.name}</Badge>
                ))}
              </div>
            </div>
            <div className="space-y-2">
              <Label>选择角色</Label>
              <div className="space-y-2">
                {roles.map((role) => (
                  <div key={role.id} className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      id={`role-${role.id}`}
                      onChange={(e) => {
                        if (e.target.checked) {
                          setUserRoles([...userRoles, role]);
                        } else {
                          setUserRoles(userRoles.filter(r => r.id !== role.id));
                        }
                      }}
                      checked={userRoles.some(r => r.id === role.id)}
                    />
                    <Label htmlFor={`role-${role.id}`}>{role.name}</Label>
                  </div>
                ))}
              </div>
            </div>
            <Button onClick={() => selectedUser && handleAssignRoles(selectedUser.id, userRoles.map(r => r.id))}>
              保存
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
