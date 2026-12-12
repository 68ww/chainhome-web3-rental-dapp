<template>
    <div>
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>用户管理</h1>
        </div>

        <!-- 用户管理内容 -->
        <div class="user-management">
            <div class="search-box">
                <input type="text" v-model="searchKeyword" placeholder="搜索用户...">
                <button class="btn btn-primary" @click="handleSearch">搜索</button>
            </div>

            <div class="user-table">
                <table>
                    <thead>
                        <tr>
                            <th>ID</th>
                            <th>用户名</th>
                            <th>手机号</th>
                            <th>角色</th>
                            <th>注册时间</th>
                            <th>操作</th>
                        </tr>
                    </thead>
                    <tbody>
                        <!-- 加载状态 -->
                        <tr v-if="loading">
                            <td colspan="6" style="text-align: center; padding: 20px;">加载中...</td>
                        </tr>
                        <!-- 无数据状态 -->
                        <tr v-else-if="users.length === 0">
                            <td colspan="6" style="text-align: center; padding: 20px;">暂无用户数据</td>
                        </tr>
                        <!-- 用户列表 -->
                        <tr v-for="user in currentPageUsers" :key="user.id">
                            <td>{{ user.id }}</td>
                            <td>{{ user.username }}</td>
                            <td>{{ user.phone }}</td>
                            <td>{{ user.role === 'landlord' ? '房东' : user.role === 'tenant' ? '租客' : user.role }}</td>
                            <td>{{ formatTime(user.created_at || user.createdAt) }}</td>
                            <td>
                                <button class="btn btn-sm btn-primary" @click="openEditModal(user)">编辑</button>
                                <button class="btn btn-sm btn-danger" @click="openDeleteModal(user)">删除</button>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <div v-if="showPagination" class="pagination">
                <button class="btn btn-sm" @click="changePage(currentPage - 1)" :disabled="currentPage === 1">上一页</button>
                <button v-for="page in totalPages" :key="page" class="btn btn-sm" :class="{ 'btn-active': currentPage === page }" @click="changePage(page)">
                    {{ page }}
                </button>
                <button class="btn btn-sm" @click="changePage(currentPage + 1)" :disabled="currentPage === totalPages">下一页</button>
            </div>

            <!-- 编辑用户模态框 -->
            <div class="modal-overlay" v-if="showEditModal" @click="closeEditModal">
                <div class="modal-content" @click.stop>
                    <div class="modal-header">
                        <h2>编辑用户</h2>
                        <button class="close-btn" @click="closeEditModal">&times;</button>
                    </div>
                    <div class="modal-body">
                        <!-- 错误信息 -->
                        <div v-if="editErrorMessage" class="error-message">
                            {{ editErrorMessage }}
                        </div>
                        
                        <!-- 成功信息 -->
                        <div v-if="editSuccessMessage" class="success-message">
                            {{ editSuccessMessage }}
                        </div>
                        
                        <form class="edit-user-form">
                            <div class="form-group">
                                <label for="edit-username">用户名</label>
                                <input type="text" id="edit-username" v-model="editFormData.username" placeholder="请输入用户名">
                            </div>
                            <div class="form-group">
                                <label for="edit-phone">手机号</label>
                                <input type="text" id="edit-phone" v-model="editFormData.phone" placeholder="请输入手机号">
                            </div>
                            <div class="form-group">
                                <label for="edit-role">角色</label>
                                <select id="edit-role" v-model="editFormData.role" disabled>
                                    <option value="landlord">房东</option>
                                    <option value="tenant">租客</option>
                                </select>
                            </div>
                        </form>
                    </div>
                    <div class="modal-footer">
                        <button class="btn btn-secondary" @click="closeEditModal">取消</button>
                        <button class="btn btn-primary" @click="submitEditUser" :disabled="isEditLoading">
                            {{ isEditLoading ? '保存中...' : '保存' }}
                        </button>
                    </div>
                </div>
            </div>

            <!-- 删除确认模态框 -->
            <div class="modal-overlay" v-if="showDeleteModal" @click="closeDeleteModal">
                <div class="modal-content" @click.stop>
                    <div class="modal-header">
                        <h2>删除用户</h2>
                        <button class="close-btn" @click="closeDeleteModal">&times;</button>
                    </div>
                    <div class="modal-body">
                        <!-- 错误信息 -->
                        <div v-if="deleteErrorMessage" class="error-message">
                            {{ deleteErrorMessage }}
                        </div>
                        
                        <!-- 成功信息 -->
                        <div v-if="deleteSuccessMessage" class="success-message">
                            {{ deleteSuccessMessage }}
                        </div>
                        
                        <div v-if="!deleteErrorMessage && !deleteSuccessMessage" class="delete-confirm">
                            <p>确定要删除用户 <strong>{{ deletingUser?.username }}</strong> 吗？</p>
                            <p v-if="deletingUser?.role === 'landlord'" class="delete-note">
                                注意：如果该房东有待审核、空置或已出租状态的房源，或有待审核的租赁申请，或有租赁合同，将无法删除。
                            </p>
                            <p v-else-if="deletingUser?.role === 'tenant'" class="delete-note">
                                注意：如果该租客有待审核的租赁申请或有租赁合同，将无法删除。
                            </p>
                        </div>
                    </div>
                    <div class="modal-footer">
                        <button class="btn btn-secondary" @click="closeDeleteModal">取消</button>
                        <button class="btn btn-danger" @click="submitDeleteUser" :disabled="isDeleteLoading">
                            {{ isDeleteLoading ? '删除中...' : '删除' }}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>
/* 页面标题 */
.page-header {
    margin-bottom: 30px;
}

.page-header h1 {
    font-size: 24px;
    font-weight: 600;
    color: #333;
    margin: 0;
}

/* 用户管理 */
.user-management {
    background: #ffffff;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 25px;
}

.search-box {
    display: flex;
    gap: 10px;
    margin-bottom: 20px;
}

.search-box input {
    flex: 1;
    padding: 10px;
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    font-size: 14px;
}

.btn {
    padding: 10px 20px;
    border: none;
    border-radius: 6px;
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.3s ease;
}

.btn-primary {
    background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
    color: white;
}

.btn-secondary {
    background: #f5f7fa;
    color: #333;
    border: 1px solid #e0e0e0;
}

.btn-sm {
    padding: 5px 10px;
    font-size: 12px;
}

.btn-danger {
    background: #ff6b6b;
    color: white;
}

/* 用户表格 */
.user-table {
    margin-bottom: 20px;
    overflow-x: auto;
}

.user-table table {
    width: 100%;
    border-collapse: collapse;
}

.user-table th,
.user-table td {
    padding: 12px;
    text-align: left;
    border-bottom: 1px solid #e0e0e0;
}

.user-table th {
    background: #f5f7fa;
    font-weight: 600;
    color: #333;
}

.user-table tr:hover {
    background: #f8f9fa;
}

/* 分页 */
.pagination {
    display: flex;
    justify-content: center;
    gap: 5px;
}

.pagination .btn-active {
    background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
    color: white;
}

/* 模态框 */
.modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
}

.modal-content {
    background: white;
    border-radius: 10px;
    width: 90%;
    max-width: 500px;
    max-height: 90vh;
    overflow-y: auto;
    box-shadow: 0 5px 25px rgba(0, 0, 0, 0.2);
}

.modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 20px;
    border-bottom: 1px solid #e0e0e0;
}

.modal-header h2 {
    font-size: 20px;
    font-weight: 600;
    color: #333;
    margin: 0;
}

.close-btn {
    background: none;
    border: none;
    font-size: 24px;
    cursor: pointer;
    color: #999;
    transition: color 0.3s ease;
}

.close-btn:hover {
    color: #333;
}

.modal-body {
    padding: 20px;
}

.modal-footer {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    padding: 20px;
    border-top: 1px solid #e0e0e0;
}

/* 表单样式 */
.edit-user-form {
    display: flex;
    flex-direction: column;
    gap: 15px;
}

.form-group {
    margin-bottom: 15px;
}

.form-group label {
    display: block;
    font-size: 14px;
    font-weight: 500;
    color: #666;
    margin-bottom: 8px;
}

.form-group input,
.form-group select {
    width: 100%;
    padding: 10px;
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    font-size: 14px;
    transition: border-color 0.3s ease;
}

.form-group input:focus,
.form-group select:focus {
    outline: none;
    border-color: #3a86ff;
}

/* 错误信息和成功信息 */
.error-message {
    background-color: #fee2e2;
    color: #dc2626;
    padding: 12px;
    border-radius: 6px;
    margin-bottom: 15px;
    font-size: 14px;
    border: 1px solid #fecaca;
}

.success-message {
    background-color: #d1fae5;
    color: #059669;
    padding: 12px;
    border-radius: 6px;
    margin-bottom: 15px;
    font-size: 14px;
    border: 1px solid #bbf7d0;
}

/* 删除确认样式 */
.delete-confirm {
    margin: 20px 0;
}

.delete-confirm p {
    margin: 10px 0;
    line-height: 1.5;
}

.delete-note {
    color: #666;
    font-size: 14px;
    margin-top: 15px !important;
    padding: 10px;
    background-color: #f8f9fa;
    border-radius: 6px;
    border-left: 3px solid #3a86ff;
}
</style>

<script setup>
import { ref, onMounted, computed } from 'vue';

// 用户列表
const users = ref([]);
// 原始用户列表（用于搜索）
const originalUsers = ref([]);
// 加载状态
const loading = ref(false);
// 搜索关键词
const searchKeyword = ref('');
// 分页相关
const currentPage = ref(1);
const itemsPerPage = ref(5);

// 计算当前页的用户
const currentPageUsers = computed(() => {
    const startIndex = (currentPage.value - 1) * itemsPerPage.value;
    const endIndex = startIndex + itemsPerPage.value;
    return users.value.slice(startIndex, endIndex);
});

// 计算总页数
const totalPages = computed(() => {
    return Math.ceil(users.value.length / itemsPerPage.value);
});

// 计算是否显示分页控件
const showPagination = computed(() => {
    return users.value.length > 0;
});

// 获取用户列表
const fetchUsers = async () => {
    loading.value = true;
    try {
        const response = await fetch('http://localhost:8080/api/users');
        if (!response.ok) {
            throw new Error('获取用户列表失败');
        }
        const data = await response.json();
        if (data.code === 200) {
            // 过滤掉管理员角色，只保留房东和租客
            const filteredUsers = data.data.filter(user => user.role !== 'admin');
            users.value = filteredUsers;
            originalUsers.value = filteredUsers;
        } else {
            console.error('获取用户列表失败:', data.message);
            users.value = [];
            originalUsers.value = [];
        }
    } catch (error) {
        console.error('获取用户列表失败:', error);
        users.value = [];
        originalUsers.value = [];
    } finally {
        loading.value = false;
    }
};

// 处理搜索
const handleSearch = () => {
    if (searchKeyword.value.trim() === '') {
        users.value = originalUsers.value;
    } else {
        const keyword = searchKeyword.value.toLowerCase().trim();
        users.value = originalUsers.value.filter(user => 
            user.username.toLowerCase().includes(keyword) ||
            user.phone.toLowerCase().includes(keyword) ||
            (user.role === 'landlord' ? '房东' : '租客').includes(keyword)
        );
    }
    currentPage.value = 1; // 搜索后重置到第一页
};

// 切换页码
const changePage = (page) => {
    if (page >= 1 && page <= totalPages.value) {
        currentPage.value = page;
    }
};

// 格式化时间，移除T和+08:00
const formatTime = (timeString) => {
    if (!timeString) return '';
    return timeString.replace('T', ' ').replace('+08:00', '');
};

// 编辑模态框相关
const showEditModal = ref(false);
const editingUser = ref(null);
const editFormData = ref({
    id: '',
    username: '',
    phone: '',
    role: ''
});
const isEditLoading = ref(false);
const editErrorMessage = ref('');
const editSuccessMessage = ref('');

// 打开编辑模态框
const openEditModal = (user) => {
    editingUser.value = user;
    editFormData.value = {
        id: user.id,
        username: user.username,
        phone: user.phone,
        role: user.role
    };
    editErrorMessage.value = '';
    editSuccessMessage.value = '';
    showEditModal.value = true;
};

// 关闭编辑模态框
const closeEditModal = () => {
    showEditModal.value = false;
    editingUser.value = null;
    editFormData.value = {
        id: '',
        username: '',
        phone: '',
        role: ''
    };
    editErrorMessage.value = '';
    editSuccessMessage.value = '';
};

// 提交编辑用户
const submitEditUser = async () => {
    // 验证表单
    if (!editFormData.value.username) {
        editErrorMessage.value = '请输入用户名';
        return;
    }
    if (!editFormData.value.phone) {
        editErrorMessage.value = '请输入手机号';
        return;
    }
    if (!editFormData.value.role) {
        editErrorMessage.value = '请选择角色';
        return;
    }

    isEditLoading.value = true;
    editErrorMessage.value = '';
    editSuccessMessage.value = '';

    try {
        const response = await fetch('http://localhost:8080/api/users/update', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(editFormData.value)
        });

        if (!response.ok) {
            throw new Error('更新用户失败');
        }

        const data = await response.json();
        if (data.code === 200) {
            editSuccessMessage.value = '更新用户成功';
            // 重新获取用户列表
            await fetchUsers();
            // 3秒后关闭模态框
            setTimeout(() => {
                closeEditModal();
            }, 1500);
        } else {
            editErrorMessage.value = data.message || '更新用户失败';
        }
    } catch (error) {
        console.error('更新用户失败:', error);
        editErrorMessage.value = '更新用户失败，请稍后重试';
    } finally {
        isEditLoading.value = false;
    }
};

// 删除模态框相关
const showDeleteModal = ref(false);
const deletingUser = ref(null);
const isDeleteLoading = ref(false);
const deleteErrorMessage = ref('');
const deleteSuccessMessage = ref('');

// 打开删除模态框
const openDeleteModal = (user) => {
    deletingUser.value = user;
    deleteErrorMessage.value = '';
    deleteSuccessMessage.value = '';
    showDeleteModal.value = true;
};

// 关闭删除模态框
const closeDeleteModal = () => {
    showDeleteModal.value = false;
    deletingUser.value = null;
    deleteErrorMessage.value = '';
    deleteSuccessMessage.value = '';
};

// 提交删除用户
const submitDeleteUser = async () => {
    if (!deletingUser.value) return;

    isDeleteLoading.value = true;
    deleteErrorMessage.value = '';
    deleteSuccessMessage.value = '';

    try {
        const response = await fetch('http://localhost:8080/api/users/delete', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ id: deletingUser.value.id })
        });

        if (!response.ok) {
            throw new Error('删除用户失败');
        }

        const data = await response.json();
        if (data.code === 200) {
            deleteSuccessMessage.value = '删除用户成功';
            // 重新获取用户列表
            await fetchUsers();
            // 3秒后关闭模态框
            setTimeout(() => {
                closeDeleteModal();
            }, 1500);
        } else {
            deleteErrorMessage.value = data.message || '删除用户失败';
        }
    } catch (error) {
        console.error('删除用户失败:', error);
        deleteErrorMessage.value = '删除用户失败，请稍后重试';
    } finally {
        isDeleteLoading.value = false;
    }
};

// 组件挂载时获取用户列表
onMounted(() => {
    fetchUsers();
});
</script>