<template>
    <div>
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>房客管理</h1>
        </div>

        <!-- 房客管理内容 -->
        <div class="tenant-management">
            <div class="search-box">
                <input type="text" v-model="searchKeyword" placeholder="搜索房客..." @input="handleSearch">
                <button class="btn btn-primary" @click="handleSearch">搜索</button>
            </div>

            <!-- 加载状态 -->
            <div v-if="loading" class="loading-state">
                <div class="loading-spinner"></div>
                <p>加载中...</p>
            </div>
            
            <!-- 无房客状态 -->
            <div v-else-if="!tenants || tenants.length === 0" class="empty-state">
                <div class="empty-icon">👤</div>
                <h3>暂无生效的租赁合同</h3>
                <p>当有房客签订并生效的租赁合同时，会显示在这里</p>
            </div>

            <!-- 房客列表 -->
            <div v-else class="tenant-list">
                <div v-for="tenant in paginatedTenants" :key="tenant.id" class="tenant-card">
                    <div class="tenant-avatar">{{ tenant.tenant_username ? tenant.tenant_username.charAt(0) : '客' }}</div>
                    <div class="tenant-info">
                        <h3>{{ tenant.tenant_username || '房客 #' + tenant.tenant_id }}</h3>
                        <p>{{ tenant.property_title || '未知房源' }}</p>
                        <p>租赁期限：{{ formatDate(tenant.start_date) }} 至 {{ formatDate(tenant.end_date) }}</p>
                    </div>
                    <div class="tenant-actions">
                        <button class="btn btn-sm btn-primary" @click="viewTenantDetail(tenant)">查看详情</button>
                    </div>
                </div>
            </div>

            <!-- 分页控件 -->
            <div v-if="!loading && filteredTenants.length > 0" class="pagination">
                <button class="btn btn-sm" @click="currentPage > 1 && currentPage--" :disabled="currentPage === 1">上一页</button>
                <button 
                    v-for="page in totalPages" 
                    :key="page"
                    class="btn btn-sm" 
                    :class="{ 'btn-active': currentPage === page }"
                    @click="currentPage = page"
                >
                    {{ page }}
                </button>
                <button class="btn btn-sm" @click="currentPage < totalPages && currentPage++" :disabled="currentPage === totalPages">下一页</button>
            </div>

            <!-- 房客详情模态框 -->
            <div class="modal-overlay" v-if="showDetailModal" @click="closeDetailModal">
                <div class="modal-content" @click.stop>
                    <div class="modal-header">
                        <h2>房客详情</h2>
                        <button class="close-btn" @click="closeDetailModal">&times;</button>
                    </div>
                    <div class="modal-body" v-if="selectedTenant">
                        <div class="detail-section">
                            <h3>基本信息</h3>
                            <div class="detail-grid">
                                <div class="detail-item">
                                    <label>房客姓名</label>
                                    <span>{{ selectedTenant.tenant_username || '房客 #' + selectedTenant.tenant_id }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>电话号码</label>
                                    <span>{{ selectedTenant.tenant_phone || selectedTenant.phone || '未知' }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>房源信息</label>
                                    <span>{{ selectedTenant.property_title || '未知房源' }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>租赁期限</label>
                                    <span>{{ formatDate(selectedTenant.start_date) }} 至 {{ formatDate(selectedTenant.end_date) }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>租金</label>
                                    <span>¥{{ selectedTenant.rent_amount || selectedTenant.rent }}/月</span>
                                </div>
                                <div class="detail-item">
                                    <label>押金</label>
                                    <span>¥{{ selectedTenant.deposit_amount || selectedTenant.deposit }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>合约状态</label>
                                    <span>{{ selectedTenant.status === 'active' ? '已生效' : selectedTenant.status === 'pending' ? '待生效' : selectedTenant.status === 'expired' ? '已到期' : selectedTenant.status === 'terminated' ? '已终止' : selectedTenant.status }}</span>
                                </div>
                            </div>
                        </div>
                    </div>
                    <div class="modal-footer">
                        <button class="btn btn-primary" @click="closeDetailModal">关闭</button>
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

/* 房客管理 */
.tenant-management {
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

/* 房客列表 */
.tenant-list {
    display: flex;
    flex-direction: column;
    gap: 20px;
    margin-bottom: 20px;
}

.tenant-card {
    display: flex;
    align-items: center;
    gap: 20px;
    background: #ffffff;
    border: 1px solid #e0e0e0;
    border-radius: 10px;
    padding: 20px;
    transition: all 0.3s ease;
}

.tenant-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.1);
}

.tenant-avatar {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    font-weight: 600;
    font-size: 24px;
}

.tenant-info {
    flex: 1;
}

.tenant-info h3 {
    font-size: 16px;
    font-weight: 600;
    color: #333;
    margin-bottom: 5px;
}

.tenant-info p {
    font-size: 14px;
    color: #666;
    margin-bottom: 5px;
}

.tenant-actions {
    display: flex;
    gap: 10px;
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

/* 加载状态 */
.loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 0;
    color: #666;
}

.loading-spinner {
    width: 40px;
    height: 40px;
    border: 3px solid #f3f3f3;
    border-top: 3px solid #3a86ff;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 15px;
}

@keyframes spin {
    0% { transform: rotate(0deg); }
    100% { transform: rotate(360deg); }
}

/* 空状态 */
.empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 0;
    color: #666;
    text-align: center;
}

.empty-icon {
    font-size: 60px;
    margin-bottom: 20px;
}

.empty-state h3 {
    font-size: 18px;
    font-weight: 600;
    margin-bottom: 10px;
    color: #333;
}

.empty-state p {
    font-size: 14px;
    color: #999;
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
    max-width: 600px;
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

/* 详情样式 */
.detail-section {
    margin-bottom: 20px;
}

.detail-section h3 {
    font-size: 16px;
    font-weight: 600;
    color: #333;
    margin-bottom: 15px;
}

.detail-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 15px;
}

.detail-item {
    display: flex;
    flex-direction: column;
    gap: 5px;
}

.detail-item label {
    font-size: 14px;
    font-weight: 500;
    color: #666;
}

.detail-item span {
    font-size: 14px;
    color: #333;
}
</style>

<script setup>
import { ref, onMounted, inject, computed } from 'vue';

// 房客列表
const tenants = ref([]);
// 加载状态
const loading = ref(false);
// 搜索关键词
const searchKeyword = ref('');
// 分页相关
const currentPage = ref(1);
const pageSize = ref(5);
// 详情模态框
const showDetailModal = ref(false);
const selectedTenant = ref(null);

// 计算过滤后的房客列表（只显示合同状态为生效的）
const filteredTenants = computed(() => {
    let filtered = tenants.value;
    
    // 搜索筛选
    if (searchKeyword.value) {
        const keyword = searchKeyword.value.toLowerCase();
        filtered = filtered.filter(tenant => {
            return (
                (tenant.tenant_username && tenant.tenant_username.toLowerCase().includes(keyword)) ||
                (tenant.tenant_phone && tenant.tenant_phone.includes(keyword)) ||
                (tenant.property_title && tenant.property_title.toLowerCase().includes(keyword)) ||
                tenant.tenant_id.toString().includes(keyword)
            );
        });
    }
    
    return filtered;
});

// 计算分页后的房客列表
const paginatedTenants = computed(() => {
    const startIndex = (currentPage.value - 1) * pageSize.value;
    const endIndex = startIndex + pageSize.value;
    return filteredTenants.value.slice(startIndex, endIndex);
});

// 计算总页数
const totalPages = computed(() => {
    return Math.ceil(filteredTenants.value.length / pageSize.value);
});

// 获取房客列表
const fetchTenants = async () => {
    loading.value = true;
    try {
        // 从localStorage获取用户信息
        const userInfoStr = localStorage.getItem('userInfo');
        if (!userInfoStr) {
            console.error('用户未登录');
            loading.value = false;
            return;
        }
        
        const userInfo = JSON.parse(userInfoStr);
        const landlordId = userInfo.id;
        
        // 调用后端API获取房客列表
        const response = await fetch(`http://localhost:8080/api/leases?landlord_id=${landlordId}`);
        if (!response.ok) {
            throw new Error('获取房客列表失败');
        }
        
        const data = await response.json();
        if (data.code === 200) {
            // 过滤出合同状态为生效的房客
            tenants.value = (data.data || []).filter(contract => contract.status === 'active');
            console.log('获取房客列表成功，共', tenants.value.length, '条');
            console.log('房客数据:', tenants.value);
        } else {
            console.error('获取房客列表失败:', data.message);
        }
    } catch (error) {
        console.error('获取房客列表失败:', error);
    } finally {
        loading.value = false;
    }
};

// 处理搜索
const handleSearch = () => {
    currentPage.value = 1;
    // 搜索逻辑已经在computed中实现
};

// 格式化日期
const formatDate = (dateString) => {
    if (!dateString) return '';
    const date = new Date(dateString);
    return date.toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit'
    });
};

// 查看房客详情
const viewTenantDetail = (tenant) => {
    selectedTenant.value = tenant;
    showDetailModal.value = true;
};

// 关闭详情模态框
const closeDetailModal = () => {
    showDetailModal.value = false;
    selectedTenant.value = null;
};

// 组件挂载时获取房客列表
onMounted(() => {
    fetchTenants();
});
</script>