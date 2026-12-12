<template>
    <div class="main-content">
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>个人中心</h1>
        </div>

        <!-- 个人中心内容 -->
        <div class="personal-center">
            <div class="profile-section">
                <div class="profile-header">
                    <div class="profile-avatar">
                        <div class="avatar-text">{{ avatarText }}</div>
                    </div>
                    <div class="profile-info">
                        <h2>{{ username }}</h2>
                        <p>租客</p>
                        <p>{{ phone }}</p>
                    </div>
                    <div class="profile-actions">
                        <button class="btn btn-primary" @click="openEditModal">编辑资料</button>
                        <button class="btn btn-secondary" @click="openPasswordModal">修改密码</button>
                        <button class="btn btn-secondary" @click="openDeleteModal">注销账号</button>
                    </div>
                </div>
            </div>

            <!-- 编辑个人信息模态框 -->
            <div class="modal-overlay" v-if="showEditModal" @click="closeEditModal">
                <div class="modal-content" @click.stop>
                    <div class="modal-header">
                        <h2>编辑个人信息</h2>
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

            <!-- 注销账号模态框 -->
            <div class="modal-overlay" v-if="showDeleteModal" @click="closeDeleteModal">
                <div class="modal-content" @click.stop>
                    <div class="modal-header">
                        <h2>注销账号</h2>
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
                            <p>确定要注销账号吗？此操作不可恢复。</p>
                            <p class="delete-note">
                                注意：如果您有待审核的租赁申请或有租赁合同，将无法注销。
                            </p>
                            <div class="form-group">
                                <label for="delete-password">请输入密码验证</label>
                                <input type="password" id="delete-password" v-model="deleteFormData.password" placeholder="请输入登录密码">
                            </div>
                        </div>
                    </div>
                    <div class="modal-footer">
                        <button class="btn btn-secondary" @click="closeDeleteModal">取消</button>
                        <button class="btn btn-danger" @click="submitDeleteUser" :disabled="isDeleteLoading">
                            {{ isDeleteLoading ? '注销中...' : '注销' }}
                        </button>
                    </div>
                </div>
            </div>

            <!-- 修改密码模态框 -->
            <div class="modal-overlay" v-if="showPasswordModal" @click="closePasswordModal">
                <div class="modal-content" @click.stop>
                    <div class="modal-header">
                        <h2>修改密码</h2>
                        <button class="close-btn" @click="closePasswordModal">&times;</button>
                    </div>
                    <div class="modal-body">
                        <!-- 错误信息 -->
                        <div v-if="passwordErrorMessage" class="error-message">
                            {{ passwordErrorMessage }}
                        </div>
                        
                        <!-- 成功信息 -->
                        <div v-if="passwordSuccessMessage" class="success-message">
                            {{ passwordSuccessMessage }}
                        </div>
                        
                        <div v-if="!passwordErrorMessage && !passwordSuccessMessage" class="password-form">
                            <div class="form-group">
                                <label for="old-password">旧密码</label>
                                <input type="password" id="old-password" v-model="passwordFormData.oldPassword" placeholder="请输入旧密码">
                            </div>
                            <div class="form-group">
                                <label for="new-password">新密码</label>
                                <input type="password" id="new-password" v-model="passwordFormData.newPassword" placeholder="请输入新密码">
                            </div>
                            <div class="form-group">
                                <label for="confirm-password">确认新密码</label>
                                <input type="password" id="confirm-password" v-model="passwordFormData.confirmPassword" placeholder="请确认新密码">
                            </div>
                        </div>
                    </div>
                    <div class="modal-footer">
                        <button class="btn btn-secondary" @click="closePasswordModal">取消</button>
                        <button class="btn btn-primary" @click="submitChangePassword" :disabled="isPasswordLoading">
                            {{ isPasswordLoading ? '修改中...' : '修改' }}
                        </button>
                    </div>
                </div>
            </div>


        </div>
    </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'; 

// 用户信息
const username = ref('租客');
const phone = ref('13800138000');
const avatarText = ref('租');

// 编辑模态框相关
const showEditModal = ref(false);
const editFormData = ref({
    id: '',
    username: '',
    phone: '',
    role: 'tenant'
});
const isEditLoading = ref(false);
const editErrorMessage = ref('');
const editSuccessMessage = ref('');

// 打开编辑模态框
const openEditModal = () => {
    // 从localStorage获取用户信息
    const userInfo = localStorage.getItem('userInfo');
    if (userInfo) {
        try {
            const user = JSON.parse(userInfo);
            editFormData.value = {
                id: user.id || '',
                username: user.username || '',
                phone: user.phone || '',
                role: 'tenant'
            };
        } catch (error) {
            console.error('解析用户信息失败:', error);
        }
    }
    editErrorMessage.value = '';
    editSuccessMessage.value = '';
    showEditModal.value = true;
};

// 关闭编辑模态框
const closeEditModal = () => {
    showEditModal.value = false;
    editFormData.value = {
        id: '',
        username: '',
        phone: '',
        role: 'tenant'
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
            // 更新localStorage中的用户信息
            const userInfo = localStorage.getItem('userInfo');
            if (userInfo) {
                try {
                    const user = JSON.parse(userInfo);
                    user.username = editFormData.value.username;
                    user.phone = editFormData.value.phone;
                    localStorage.setItem('userInfo', JSON.stringify(user));
                    // 更新页面显示
                    username.value = editFormData.value.username;
                    phone.value = editFormData.value.phone;
                    avatarText.value = editFormData.value.username.charAt(0);
                } catch (error) {
                    console.error('更新localStorage失败:', error);
                }
            }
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

// 注销账号相关
const showDeleteModal = ref(false);
const deleteFormData = ref({
    password: ''
});
const isDeleteLoading = ref(false);
const deleteErrorMessage = ref('');
const deleteSuccessMessage = ref('');

// 打开注销账号模态框
const openDeleteModal = () => {
    deleteFormData.value = {
        password: ''
    };
    deleteErrorMessage.value = '';
    deleteSuccessMessage.value = '';
    showDeleteModal.value = true;
};

// 关闭注销账号模态框
const closeDeleteModal = () => {
    showDeleteModal.value = false;
    deleteFormData.value = {
        password: ''
    };
    deleteErrorMessage.value = '';
    deleteSuccessMessage.value = '';
};

// 提交注销账号
const submitDeleteUser = async () => {
    // 验证密码
    if (!deleteFormData.value.password) {
        deleteErrorMessage.value = '请输入密码';
        return;
    }

    isDeleteLoading.value = true;
    deleteErrorMessage.value = '';
    deleteSuccessMessage.value = '';

    try {
        // 从localStorage获取用户信息
        const userInfo = localStorage.getItem('userInfo');
        if (!userInfo) {
            deleteErrorMessage.value = '用户信息不存在';
            isDeleteLoading.value = false;
            return;
        }

        const user = JSON.parse(userInfo);
        
        const response = await fetch('http://localhost:8080/api/users/delete', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ 
                id: user.id,
                password: deleteFormData.value.password 
            })
        });

        if (!response.ok) {
            throw new Error('注销账号失败');
        }

        const data = await response.json();
        if (data.code === 200) {
            deleteSuccessMessage.value = '注销账号成功';
            // 清除localStorage
            localStorage.removeItem('userInfo');
            // 3秒后跳转到登录页面
            setTimeout(() => {
                window.location.href = '/';
            }, 1500);
        } else {
            deleteErrorMessage.value = data.message || '注销账号失败';
        }
    } catch (error) {
        console.error('注销账号失败:', error);
        deleteErrorMessage.value = '注销账号失败，请稍后重试';
    } finally {
        isDeleteLoading.value = false;
    }
};

// 组件挂载时获取用户信息
onMounted(() => {
    // 从localStorage获取用户信息
    const userInfo = localStorage.getItem('userInfo');
    if (userInfo) {
        try {
            const user = JSON.parse(userInfo);
            username.value = user.username;
            phone.value = user.phone;
            // 取用户名的第一个字作为头像文本
            if (user.username) {
                avatarText.value = user.username.charAt(0);
            }
        } catch (error) {
            console.error('解析用户信息失败:', error);
        }
    }
});

// 修改密码相关
const showPasswordModal = ref(false);
const passwordFormData = ref({
    oldPassword: '',
    newPassword: '',
    confirmPassword: ''
});
const isPasswordLoading = ref(false);
const passwordErrorMessage = ref('');
const passwordSuccessMessage = ref('');

// 打开修改密码模态框
const openPasswordModal = () => {
    passwordFormData.value = {
        oldPassword: '',
        newPassword: '',
        confirmPassword: ''
    };
    passwordErrorMessage.value = '';
    passwordSuccessMessage.value = '';
    showPasswordModal.value = true;
};

// 关闭修改密码模态框
const closePasswordModal = () => {
    showPasswordModal.value = false;
    passwordFormData.value = {
        oldPassword: '',
        newPassword: '',
        confirmPassword: ''
    };
    passwordErrorMessage.value = '';
    passwordSuccessMessage.value = '';
};

// 提交修改密码
const submitChangePassword = async () => {
    // 验证表单
    if (!passwordFormData.value.oldPassword) {
        passwordErrorMessage.value = '请输入旧密码';
        return;
    }
    if (!passwordFormData.value.newPassword) {
        passwordErrorMessage.value = '请输入新密码';
        return;
    }
    if (passwordFormData.value.newPassword !== passwordFormData.value.confirmPassword) {
        passwordErrorMessage.value = '两次输入的密码不一致';
        return;
    }

    isPasswordLoading.value = true;
    passwordErrorMessage.value = '';
    passwordSuccessMessage.value = '';

    try {
        // 从localStorage获取用户信息
        const userInfo = localStorage.getItem('userInfo');
        if (!userInfo) {
            passwordErrorMessage.value = '用户信息不存在';
            isPasswordLoading.value = false;
            return;
        }

        const user = JSON.parse(userInfo);
        
        const response = await fetch('http://localhost:8080/api/users/change-password', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ 
                id: user.id,
                oldPassword: passwordFormData.value.oldPassword,
                newPassword: passwordFormData.value.newPassword 
            })
        });

        if (!response.ok) {
            throw new Error('修改密码失败');
        }

        const data = await response.json();
        if (data.code === 200) {
            passwordSuccessMessage.value = '修改密码成功，即将退出登录';
            // 3秒后清除localStorage并跳转到登录页面
            setTimeout(() => {
                localStorage.removeItem('userInfo');
                window.location.href = '/';
            }, 1500);
        } else {
            passwordErrorMessage.value = data.message || '修改密码失败';
        }
    } catch (error) {
        console.error('修改密码失败:', error);
        passwordErrorMessage.value = '修改密码失败，请稍后重试';
    } finally {
        isPasswordLoading.value = false;
    }
};
</script>

<style scoped>
/* 主内容区 */
.main-content {
    max-width: 1200px;
    margin: 0 auto;
    padding: 30px;
}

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

/* 个人中心 */
.personal-center {
    display: flex;
    flex-direction: column;
    gap: 30px;
}

/* 个人资料 */
.profile-section {
    background: #ffffff;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 25px;
}

.profile-header {
    display: flex;
    align-items: center;
    gap: 20px;
}

.profile-avatar {
    width: 100px;
    height: 100px;
    border-radius: 50%;
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    font-weight: 600;
    font-size: 32px;
}

.avatar-text {
    text-align: center;
}

.profile-info {
    flex: 1;
}

.profile-info h2 {
    font-size: 20px;
    font-weight: 600;
    color: #333;
    margin-bottom: 5px;
}

.profile-info p {
    font-size: 14px;
    color: #666;
    margin-bottom: 5px;
}

.profile-actions {
    display: flex;
    gap: 10px;
}



/* 按钮样式 */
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
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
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

.form-group input {
    width: 100%;
    padding: 10px;
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    font-size: 14px;
    transition: border-color 0.3s ease;
}

.form-group input:focus {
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
</style>