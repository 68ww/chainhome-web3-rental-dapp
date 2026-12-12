<template>
    <div>
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>租赁管理</h1>
        </div>

        <!-- 标签页 -->
        <div class="tabs">
            <button 
                class="tab-btn" 
                :class="{ active: activeTab === 'contracts' }" 
                @click="activeTab = 'contracts'"
            >
                租赁合同
            </button>
            <button 
                class="tab-btn" 
                :class="{ active: activeTab === 'applications' }" 
                @click="activeTab = 'applications'"
            >
                租赁申请
            </button>
        </div>

        <!-- 租赁合同内容 -->
        <div v-if="activeTab === 'contracts'" class="lease-contract">
            <div class="search-box">
                <input type="text" v-model="contractSearch" placeholder="搜索合约...">
                <select v-model="contractStatus" @change="fetchContracts">
                    <option value="all">所有状态</option>
                    <option value="active">已生效</option>
                    <option value="expired">已到期</option>
                    <option value="pending">待生效</option>
                    <option value="terminated">已终止</option>
                </select>
                <button class="btn btn-primary" @click="fetchContracts">搜索</button>
            </div>

            <!-- 加载状态 -->
            <div v-if="contractLoading" class="loading-state">
                <div class="loading-spinner"></div>
                <p>加载中...</p>
            </div>

            <!-- 无合同状态 -->
            <div v-else-if="!contracts || contracts.length === 0" class="empty-state">
                <div class="empty-icon">📄</div>
                <h3>暂无租赁合同</h3>
                <p>暂无租赁合同</p>
            </div>

            <!-- 合同列表 -->
            <div v-else class="contract-list">
                <div v-for="contract in paginatedContracts" :key="contract.id" class="contract-card">
                    <div class="contract-header">
                        <h3>租赁合约 #{{ contract.id.toString().padStart(6, '0') }}</h3>
                        <div 
                            :class="{
                                'contract-status': true,
                                'status-active': contract.status === 'active',
                                'status-expired': contract.status === 'expired',
                                'status-pending': contract.status === 'pending',
                                'status-terminated': contract.status === 'terminated'
                            }"
                        >
                            {{ getContractStatusText(contract.status) }}
                        </div>
                    </div>
                    <div class="contract-info">
                        <div class="info-item">
                            <span class="label">租客：</span>
                            <span class="value">{{ contract.tenant_username || '租客 #' + contract.tenant_id }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">房源：</span>
                            <span class="value">{{ contract.property_title || '房源 #' + contract.property_id }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租金：</span>
                            <span class="value">¥{{ contract.rent_amount }}/月</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租期：</span>
                            <span class="value">{{ formatDateOnly(contract.start_date) }} 至 {{ formatDateOnly(contract.end_date) }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">合约地址：</span>
                            <span class="value hash-value">{{ contract.transaction_hash || '未上链' }}</span>
                        </div>
                    </div>
                    <div class="contract-actions">
                        <button class="btn btn-sm btn-primary" @click="viewContractDetail(contract)">查看详情</button>
                    </div>
                </div>
            </div>

            <div v-if="!contractLoading && filteredContracts.length > 0" class="pagination">
                <button class="btn btn-sm" @click="contractCurrentPage > 1 && (contractCurrentPage--, fetchContracts())" :disabled="contractCurrentPage === 1">上一页</button>
                <button 
                    v-for="page in contractTotalPages" 
                    :key="page"
                    class="btn btn-sm" 
                    :class="{ 'btn-active': contractCurrentPage === page }"
                    @click="contractCurrentPage = page; fetchContracts()"
                >
                    {{ page }}
                </button>
                <button class="btn btn-sm" @click="contractCurrentPage < contractTotalPages && (contractCurrentPage++, fetchContracts())" :disabled="contractCurrentPage === contractTotalPages">下一页</button>
            </div>
        </div>

        <!-- 租赁申请内容 -->
        <div v-if="activeTab === 'applications'" class="lease-contract">
            <div class="search-box">
                <input type="text" v-model="applicationSearch" placeholder="搜索租赁申请...">
                <select v-model="applicationStatus">
                    <option value="all">所有状态</option>
                    <option value="pending">待审核</option>
                    <option value="approved">已通过</option>
                    <option value="rejected">已拒绝</option>
                    <option value="cancelled">已撤销</option>
                </select>
                <button class="btn btn-primary" @click="fetchApplications">搜索</button>
            </div>

            <!-- 加载状态 -->
            <div v-if="loading" class="loading-state">
                <div class="loading-spinner"></div>
                <p>加载中...</p>
            </div>

            <!-- 无申请状态 -->
            <div v-else-if="!applications || applications.length === 0" class="empty-state">
                <div class="empty-icon">📝</div>
                <h3>暂无租赁申请</h3>
                <p>暂无用户提交的租赁申请</p>
            </div>

            <!-- 申请列表 -->
            <div v-else class="contract-list">
                <div v-for="app in paginatedApplications" :key="app.id" class="contract-card">
                    <div class="contract-header">
                        <h3>租赁申请 #{{ app.id.toString().padStart(6, '0') }}</h3>
                        <div 
                            :class="{
                                'contract-status': true,
                                'status-pending': app.status === 'pending',
                                'status-approved': app.status === 'approved',
                                'status-rejected': app.status === 'rejected',
                                'status-cancelled': app.status === 'cancelled'
                            }"
                        >
                            {{ getStatusText(app.status) }}
                        </div>
                    </div>
                    <div class="contract-info">
                        <div class="info-item">
                            <span class="label">房源：</span>
                            <span class="value">{{ app.property_title || '未知房源' }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租客：</span>
                            <span class="value">{{ app.tenant_username || app.tenant_id }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租赁期限：</span>
                            <span class="value">{{ app.lease_term }}个月</span>
                        </div>
                        <div class="info-item">
                            <span class="label">入住时间：</span>
                            <span class="value">{{ formatDateOnly(app.move_in_date) }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">申请时间：</span>
                            <span class="value">{{ formatDate(app.created_at) }}</span>
                        </div>
                        <div v-if="app.notes" class="info-item">
                            <span class="label">特殊需求：</span>
                            <span class="value">{{ app.notes }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">区块链交易：</span>
                            <span class="value hash-value">{{ app.transaction_hash || '未上链' }}</span>
                        </div>
                    </div>
                    <div class="contract-actions">
                        <button class="btn btn-sm btn-primary" @click="viewApplicationDetail(app)">查看详情</button>
                        <button v-if="app.status === 'pending'" class="btn btn-sm btn-success" @click="approveApplication(app)">通过</button>
                        <button v-if="app.status === 'pending'" class="btn btn-sm btn-danger" @click="rejectApplication(app)">拒绝</button>
                    </div>
                </div>
            </div>

            <div v-if="!loading && filteredApplications.length > 0" class="pagination">
                <button class="btn btn-sm" @click="applicationCurrentPage > 1 && (applicationCurrentPage--, fetchApplications())" :disabled="applicationCurrentPage === 1">上一页</button>
                <button 
                    v-for="page in applicationTotalPages" 
                    :key="page"
                    class="btn btn-sm" 
                    :class="{ 'btn-active': applicationCurrentPage === page }"
                    @click="applicationCurrentPage = page; fetchApplications()"
                >
                    {{ page }}
                </button>
                <button class="btn btn-sm" @click="applicationCurrentPage < applicationTotalPages && (applicationCurrentPage++, fetchApplications())" :disabled="applicationCurrentPage === applicationTotalPages">下一页</button>
            </div>
        </div>

        <!-- 合同详情弹窗 -->
        <div class="modal-overlay" v-if="showContractModal" @click="showContractModal = false">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>合同详情</h2>
                    <button class="close-btn" @click="showContractModal = false">×</button>
                </div>
                <div class="modal-body">
                    <div v-if="selectedContract" class="application-info">
                        <div class="info-item">
                            <span class="label">合同编号：</span>
                            <span class="value">LC{{ selectedContract.id.toString().padStart(6, '0') }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">房源信息：</span>
                            <span class="value">{{ selectedContract.property_title || '房源 #' + selectedContract.property_id }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租客：</span>
                            <span class="value">{{ selectedContract.tenant_username || selectedContract.tenant_id }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租赁期限：</span>
                            <span class="value">{{ formatDateOnly(selectedContract.start_date) }} 至 {{ formatDateOnly(selectedContract.end_date) }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租金：</span>
                            <span class="value">¥{{ selectedContract.rent_amount }}/月</span>
                        </div>
                        <div class="info-item">
                            <span class="label">押金：</span>
                            <span class="value">¥{{ selectedContract.deposit_amount }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">合同状态：</span>
                            <span 
                                :class="{
                                    'contract-status': true,
                                    'status-active': selectedContract.status === 'active',
                                    'status-pending': selectedContract.status === 'pending',
                                    'status-expired': selectedContract.status === 'expired',
                                    'status-terminated': selectedContract.status === 'terminated'
                                }"
                            >
                                {{ getContractStatusText(selectedContract.status) }}
                            </span>
                        </div>
                        <div class="info-item">
                            <span class="label">创建时间：</span>
                            <span class="value">{{ formatDate(selectedContract.created_at) }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">区块链交易：</span>
                            <span class="value hash-value">{{ selectedContract.transaction_hash || '未上链' }}</span>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="showContractModal = false">关闭</button>
                </div>
            </div>
        </div>

        <!-- 申请详情弹窗 -->
        <div class="modal-overlay" v-if="showApplicationModal" @click="showApplicationModal = false">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>申请详情</h2>
                    <button class="close-btn" @click="showApplicationModal = false">×</button>
                </div>
                <div class="modal-body">
                    <div v-if="selectedApplication" class="application-info">
                        <div class="info-item">
                            <span class="label">申请编号：</span>
                            <span class="value">RA{{ selectedApplication.id.toString().padStart(6, '0') }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">房源信息：</span>
                            <span class="value">{{ selectedApplication.property_title || '未知房源' }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租客：</span>
                            <span class="value">{{ selectedApplication.tenant_username || selectedApplication.tenant_id }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">租赁期限：</span>
                            <span class="value">{{ selectedApplication.lease_term }}个月</span>
                        </div>
                        <div class="info-item">
                            <span class="label">入住时间：</span>
                            <span class="value">{{ formatDateOnly(selectedApplication.move_in_date) }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">特殊需求：</span>
                            <span class="value">{{ selectedApplication.notes || '无' }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">申请时间：</span>
                            <span class="value">{{ formatDate(selectedApplication.created_at) }}</span>
                        </div>
                        <div class="info-item">
                            <span class="label">申请状态：</span>
                            <span 
                                :class="{
                                    'contract-status': true,
                                    'status-pending': selectedApplication.status === 'pending',
                                    'status-approved': selectedApplication.status === 'approved',
                                    'status-rejected': selectedApplication.status === 'rejected',
                                    'status-cancelled': selectedApplication.status === 'cancelled'
                                }"
                            >
                                {{ getStatusText(selectedApplication.status) }}
                            </span>
                        </div>
                        <div class="info-item">
                            <span class="label">区块链交易：</span>
                            <span class="value hash-value">{{ selectedApplication.transaction_hash || '未上链' }}</span>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="showApplicationModal = false">关闭</button>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
import { ref, onMounted, inject, computed } from 'vue'; 

// 从父组件注入用户信息和Web3状态
const userId = inject('userId');
const web3 = inject('web3');
const web3Connected = inject('web3Connected');
const currentAccount = inject('currentAccount');
const accounts = inject('accounts');

// 智能合约
const propertyContract = ref(null);
const rentalApplicationContract = ref(null);
const leaseContract = ref(null);

// 标签页状态
const activeTab = ref('contracts');

// 租赁合同相关数据
const contracts = ref([]);
const contractLoading = ref(false);
const contractStatus = ref('all');
const contractSearch = ref('');
const contractCurrentPage = ref(1);
const contractPageSize = ref(5);
const showContractModal = ref(false);
const selectedContract = ref(null);

// 租赁申请相关数据
const applications = ref([]);
const loading = ref(false);
const applicationStatus = ref('all');
const applicationSearch = ref('');
const applicationCurrentPage = ref(1);
const applicationPageSize = ref(5);
const showApplicationModal = ref(false);
const selectedApplication = ref(null);

// 计算过滤后的合同
const filteredContracts = computed(() => {
    let filtered = contracts.value;
    
    // 状态筛选
    if (contractStatus.value !== 'all') {
        filtered = filtered.filter(contract => contract.status === contractStatus.value);
    }
    
    // 搜索筛选
    if (contractSearch.value) {
        const searchTerm = contractSearch.value.toLowerCase();
        filtered = filtered.filter(contract => {
            return (
                (contract.tenant_username && contract.tenant_username.toLowerCase().includes(searchTerm)) ||
                (contract.property_title && contract.property_title.toLowerCase().includes(searchTerm)) ||
                contract.id.toString().includes(searchTerm)
            );
        });
    }
    
    return filtered;
});

// 计算分页后的合同
const paginatedContracts = computed(() => {
    const startIndex = (contractCurrentPage.value - 1) * contractPageSize.value;
    const endIndex = startIndex + contractPageSize.value;
    return filteredContracts.value.slice(startIndex, endIndex);
});

// 计算合同总页数
const contractTotalPages = computed(() => {
    return Math.ceil(filteredContracts.value.length / contractPageSize.value);
});

// 计算过滤后的申请
const filteredApplications = computed(() => {
    let filtered = applications.value;
    
    // 状态筛选
    if (applicationStatus.value !== 'all') {
        filtered = filtered.filter(app => app.status === applicationStatus.value);
    }
    
    // 搜索筛选
    if (applicationSearch.value) {
        const searchTerm = applicationSearch.value.toLowerCase();
        filtered = filtered.filter(app => {
            return (
                (app.tenant_username && app.tenant_username.toLowerCase().includes(searchTerm)) ||
                (app.property_title && app.property_title.toLowerCase().includes(searchTerm)) ||
                app.id.toString().includes(searchTerm)
            );
        });
    }
    
    return filtered;
});

// 计算分页后的申请
const paginatedApplications = computed(() => {
    const startIndex = (applicationCurrentPage.value - 1) * applicationPageSize.value;
    const endIndex = startIndex + applicationPageSize.value;
    return filteredApplications.value.slice(startIndex, endIndex);
});

// 计算申请总页数
const applicationTotalPages = computed(() => {
    return Math.ceil(filteredApplications.value.length / applicationPageSize.value);
});

// 获取租赁合同列表
const fetchContracts = async () => {
    contractLoading.value = true;
    try {
        let url = 'http://localhost:8080/api/leases';
        let hasParams = false;

        if (contractStatus.value !== 'all') {
            url += `?status=${contractStatus.value}`;
            hasParams = true;
        }

        if (userId && userId.value) {
            if (hasParams) {
                url += `&landlord_id=${userId.value}`;
            } else {
                url += `?landlord_id=${userId.value}`;
            }
        }
        
        const response = await fetch(url);
        if (!response.ok) {
            throw new Error('获取租赁合同列表失败');
        }
        
        const data = await response.json();
        if (data.code === 200) {
            contracts.value = data.data || [];
            console.log('获取租赁合同列表成功，共', contracts.value.length, '条');
        } else {
            console.error('获取租赁合同列表失败:', data.message);
            contracts.value = [];
        }
    } catch (error) {
        console.error('获取租赁合同列表失败:', error);
    } finally {
        contractLoading.value = false;
    }
};

// 检查合同是否到期
const checkLeaseExpiration = async () => {
    if (!contracts.value || contracts.value.length === 0) return;
    
    const now = Math.floor(Date.now() / 1000); // 当前时间戳（秒）
    
    for (const contract of contracts.value) {
        if (contract.status === 'active') {
            // 检查合同是否到期
            const endDate = new Date(contract.end_date);
            const endTimestamp = Math.floor(endDate.getTime() / 1000);
            
            if (now > endTimestamp) {
                // 合同已到期，处理到期逻辑
                await handleLeaseExpiration(contract);
            }
        }
    }
};

// 处理合同到期
const handleLeaseExpiration = async (contract) => {
    try {
        // 检查LeaseContract是否已加载
        if (!leaseContract.value) {
            await loadContracts();
        }
        
        // 检查PropertyContract是否已加载
        if (!propertyContract.value) {
            await loadContracts();
        }
        
        // 调用智能合约退还押金
        const refundTx = await leaseContract.value.methods.refundDeposit(contract.id).send({
            from: currentAccount.value,
            gas: 3000000
        });
        console.log('链上押金退还成功:', refundTx);
        
        // 更新链上房源状态为空置
        const updatePropertyTx = await propertyContract.value.methods.updatePropertyStatus(contract.property_id, 1).send({
            from: currentAccount.value,
            gas: 3000000
        });
        console.log('链上房源状态更新成功:', updatePropertyTx);
        
        // 更新数据库中合同状态
        const contractResponse = await fetch('http://localhost:8080/api/leases/update-status', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                id: contract.id,
                status: 'expired'
            })
        });
        
        if (contractResponse.ok) {
            const contractResult = await contractResponse.json();
            console.log('更新合同状态成功:', contractResult);
        }
        
        // 更新数据库中房源状态
        const propertyResponse = await fetch('http://localhost:8080/api/properties/update-status', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                id: contract.property_id,
                status: 'published'
            })
        });
        
        if (propertyResponse.ok) {
            const propertyResult = await propertyResponse.json();
            console.log('更新房源状态成功:', propertyResult);
        }
        
        // 刷新合同列表
        await fetchContracts();
        
        // 显示成功提示
        alert('合同已到期，押金已退还，房源状态已更新为空置');
        
    } catch (error) {
        console.error('处理合同到期失败:', error);
        // 即使发生错误，也继续执行，因为链上状态可能已经更新
    }
};

// 组件挂载时加载智能合约和列表
onMounted(async () => {
    await loadContracts();
    await fetchApplications();
    await fetchContracts();
    
    // 检查合同是否到期
    setTimeout(checkLeaseExpiration, 1000);
});

// 加载智能合约
const loadContracts = async () => {
    if (!web3 || !web3.value) return;
    
    try {
        // 加载房源合约
        const propertyResponse = await fetch('/contracts/PropertyContract.json');
        const propertyContractData = await propertyResponse.json();
        
        propertyContract.value = new web3.value.eth.Contract(
            propertyContractData.abi,
            propertyContractData.networks['5777'].address
        );
        
        console.log('PropertyContract loaded:', propertyContract.value);
        
        // 加载租赁申请合约
        const rentalAppResponse = await fetch('/contracts/RentalApplicationContract.json');
        const rentalAppContractData = await rentalAppResponse.json();
        
        rentalApplicationContract.value = new web3.value.eth.Contract(
            rentalAppContractData.abi,
            rentalAppContractData.networks['5777'].address
        );
        
        console.log('RentalApplicationContract loaded:', rentalApplicationContract.value);
        
        // 加载租赁合约
        const leaseResponse = await fetch('/contracts/LeaseContract.json');
        const leaseContractData = await leaseResponse.json();
        
        leaseContract.value = new web3.value.eth.Contract(
            leaseContractData.abi,
            leaseContractData.networks['5777'].address
        );
        
        console.log('LeaseContract loaded:', leaseContract.value);
    } catch (error) {
        console.error('加载合约失败:', error);
    }
};

// 获取租赁申请列表
const fetchApplications = async () => {
    loading.value = true;
    try {
        let url = 'http://localhost:8080/api/rental-applications';
        let hasParams = false;

        if (applicationStatus.value !== 'all') {
            url += `?status=${applicationStatus.value}`;
            hasParams = true;
        }

        if (userId && userId.value) {
            if (hasParams) {
                url += `&landlord_id=${userId.value}`;
            } else {
                url += `?landlord_id=${userId.value}`;
            }
        }
        
        const response = await fetch(url);
        if (!response.ok) {
            throw new Error('获取租赁申请列表失败');
        }
        
        const data = await response.json();
        if (data.code === 200) {
            applications.value = data.data || [];
            console.log('获取租赁申请列表成功，共', applications.value.length, '条');
        } else {
            console.error('获取租赁申请列表失败:', data.message);
            applications.value = [];
        }
    } catch (error) {
        console.error('获取租赁申请列表失败:', error);
    } finally {
        loading.value = false;
    }
};

// 查看申请详情
const viewApplicationDetail = (application) => {
    selectedApplication.value = application;
    showApplicationModal.value = true;
};

// 格式化日期
const formatDate = (dateString) => {
    if (!dateString) return '';
    const date = new Date(dateString);
    return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
    });
};

// 格式化日期（仅日期部分）
const formatDateOnly = (dateString) => {
    if (!dateString) return '';
    // 处理ISO格式的日期字符串
    if (dateString.includes('T')) {
        return dateString.split('T')[0];
    }
    // 处理其他格式
    const date = new Date(dateString);
    return date.toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit'
    });
};

// 获取申请状态文本
const getStatusText = (status) => {
    const statusMap = {
        'pending': '待审核',
        'approved': '已通过',
        'rejected': '已拒绝',
        'cancelled': '已撤销'
    };
    return statusMap[status] || status;
};

// 获取合同状态文本
const getContractStatusText = (status) => {
    const statusMap = {
        'pending': '待生效',
        'active': '已生效',
        'expired': '已到期',
        'terminated': '已终止'
    };
    return statusMap[status] || status;
};

// 查看合同详情
const viewContractDetail = (contract) => {
    selectedContract.value = contract;
    showContractModal.value = true;
};

// 批准申请
const approveApplication = async (application) => {
    if (!confirm('确定要批准该租赁申请吗？')) {
        return;
    }
    
    try {
        // 打印application对象，检查是否包含property_rent字段
        console.log('Application object:', application);
        // 1. 更新链上状态
        if (web3 && web3.value && currentAccount.value && propertyContract.value && rentalApplicationContract.value) {
            // 更新链上申请状态为已通过
            try {
                await rentalApplicationContract.value.methods
                    .updateApplicationStatus(application.id, 1) // 1 表示 Approved 状态
                    .send({ 
                        from: currentAccount.value,
                        gas: 3000000
                    });
                console.log('链上申请状态更新成功');
            } catch (error) {
                console.error('更新链上申请状态失败:', error);
                // 继续执行，不中断流程
            }
        }
        
        // 2. 调用后端API更新申请状态
        const response = await fetch('http://localhost:8080/api/rental-applications/update-status', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                id: application.id,
                status: 'approved'
            })
        });
        
        if (!response.ok) {
            throw new Error('批准申请失败');
        }
        
        const result = await response.json();
        console.log('批准申请成功:', result);
        
        // 3. 创建租赁合约
        if (web3 && web3.value && currentAccount.value && leaseContract.value && rentalApplicationContract.value) {
            try {
                // 从智能合约获取申请信息，包括租客地址
                const applicationInfo = await rentalApplicationContract.value.methods
                    .getApplication(application.id)
                    .call();
                
                const tenantAddress = applicationInfo.tenant;
                console.log('获取到的租客地址:', tenantAddress);
                
                // 从房源详情获取价格信息
                let rentAmount = web3.value.utils.toWei('1', 'ether'); // 默认值 1 ETH
                let depositAmount = web3.value.utils.toWei('2', 'ether'); // 默认值 2 ETH
                
                // 尝试从application中获取房源价格信息
                if (application.property_rent && application.lease_term) {
                    // 使用每月租金作为合约租金
                    rentAmount = web3.value.utils.toWei(application.property_rent.toString(), 'ether');
                    
                    // 使用房源信息中的押金值
                    if (application.property_deposit) {
                        depositAmount = web3.value.utils.toWei(application.property_deposit.toString(), 'ether');
                    } else {
                        // 如果没有押金信息，使用租金的2倍作为押金
                        depositAmount = web3.value.utils.toWei((application.property_rent * 2).toString(), 'ether');
                    }
                }
                
                // 计算开始和结束日期
                const startDate = Math.floor(new Date(application.move_in_date).getTime() / 1000);
                const endDate = startDate + (application.lease_term * 30 * 24 * 60 * 60); // 按天计算
                
                // 创建租赁合约
                const leaseResult = await leaseContract.value.methods
                    .createLease(
                        application.property_id,
                        tenantAddress, // 使用从智能合约获取的租客地址
                        currentAccount.value, // 房东地址
                        rentAmount,
                        depositAmount,
                        startDate,
                        endDate
                    )
                    .send({ 
                        from: currentAccount.value,
                        gas: 3000000
                    });
                
                console.log('创建租赁合约成功:', leaseResult);
                
                // 4. 存储租赁合约信息到数据库
                // 计算实际的租金和押金金额（从Wei转换为ETH）
                const rentEth = web3.value.utils.fromWei(rentAmount, 'ether');
                const depositEth = web3.value.utils.fromWei(depositAmount, 'ether');
                
                const leaseResponse = await fetch('http://localhost:8080/api/leases/add', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({
                        application_id: application.id,
                        property_id: application.property_id,
                        tenant_id: application.tenant_id,
                        rent_amount: parseFloat(rentEth), // 转换为数字
                        deposit_amount: parseFloat(depositEth), // 转换为数字
                        lease_term: application.lease_term, // 添加租赁期限
                        start_date: application.move_in_date,
                        end_date: new Date(endDate * 1000).toISOString().split('T')[0],
                        transaction_hash: leaseResult.transactionHash,
                        status: 'pending'
                    })
                });
                
                if (!leaseResponse.ok) {
                    throw new Error('存储租赁合约失败');
                }
                
                const leaseDbResult = await leaseResponse.json();
                console.log('存储租赁合约成功:', leaseDbResult);
                
            } catch (error) {
                console.error('创建租赁合约失败:', error);
                // 继续执行，不中断流程
            }
        }
        
        // 5. 刷新申请列表
        await fetchApplications();
        
        // 6. 显示成功提示
        alert('批准申请成功！租赁合约已创建');
    } catch (error) {
        console.error('批准申请失败:', error);
        alert('批准申请失败，请重试！');
    }
};

// 拒绝申请
const rejectApplication = async (application) => {
    if (!confirm('确定要拒绝该租赁申请吗？')) {
        return;
    }
    
    try {
        // 1. 更新链上状态
        if (web3 && web3.value && currentAccount.value && propertyContract.value && rentalApplicationContract.value) {
            // 更新链上申请状态为已拒绝
            try {
                await rentalApplicationContract.value.methods
                    .updateApplicationStatus(application.id, 2) // 2 表示 Rejected 状态
                    .send({ 
                        from: currentAccount.value,
                        gas: 3000000
                    });
                console.log('链上申请状态更新成功');
            } catch (error) {
                console.error('更新链上申请状态失败:', error);
                // 继续执行，不中断流程
            }
        }
        
        // 2. 调用后端API更新申请状态
        const response = await fetch('http://localhost:8080/api/rental-applications/update-status', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                id: application.id,
                status: 'rejected'
            })
        });
        
        if (!response.ok) {
            throw new Error('拒绝申请失败');
        }
        
        const result = await response.json();
        console.log('拒绝申请成功:', result);
        
        // 3. 刷新申请列表
        await fetchApplications();
        
        // 4. 显示成功提示
        alert('拒绝申请成功！');
    } catch (error) {
        console.error('拒绝申请失败:', error);
        alert('拒绝申请失败，请重试！');
    }
};
</script>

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

/* 标签页 */
.tabs {
    display: flex;
    margin-bottom: 20px;
    border-bottom: 1px solid #e0e0e0;
}

.tab-btn {
    padding: 12px 24px;
    border: none;
    background: none;
    font-size: 14px;
    font-weight: 500;
    color: #666;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.3s ease;
}

.tab-btn:hover {
    color: #3a86ff;
}

.tab-btn.active {
    color: #3a86ff;
    border-bottom-color: #3a86ff;
    font-weight: 600;
}

/* 租赁合同 */
.lease-contract {
    background: #ffffff;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 25px;
}

.search-box {
    display: flex;
    gap: 10px;
    margin-bottom: 20px;
    flex-wrap: wrap;
}

.search-box input,
.search-box select {
    padding: 10px;
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    font-size: 14px;
}

.search-box input {
    flex: 1;
    min-width: 200px;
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

.btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
}

/* 合约列表 */
.contract-list {
    display: flex;
    flex-direction: column;
    gap: 20px;
    margin-bottom: 20px;
}

.contract-card {
    background: #ffffff;
    border: 1px solid #e0e0e0;
    border-radius: 10px;
    padding: 20px;
    transition: all 0.3s ease;
}

.contract-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.1);
}

.contract-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 15px;
}

.contract-header h3 {
    font-size: 16px;
    font-weight: 600;
    color: #333;
    margin: 0;
}

.contract-status {
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 500;
}

.status-active {
    background: rgba(39, 174, 96, 0.1);
    color: #27ae60;
}

.status-expired {
    background: rgba(231, 76, 60, 0.1);
    color: #e74c3c;
}

.status-pending {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.status-approved {
    background: rgba(39, 174, 96, 0.1);
    color: #27ae60;
}

.status-rejected {
    background: rgba(231, 76, 60, 0.1);
    color: #e74c3c;
}

.status-cancelled {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.contract-info {
    margin-bottom: 15px;
}

.info-item {
    display: flex;
    margin-bottom: 10px;
}

.info-item .label {
    width: 100px;
    font-weight: 500;
    color: #666;
}

.info-item .value {
    flex: 1;
    color: #333;
}

.contract-actions {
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
    border: 4px solid #f3f3f3;
    border-top: 4px solid #3a86ff;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 16px;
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
    font-size: 48px;
    margin-bottom: 16px;
}

.empty-state h3 {
    margin: 0 0 8px 0;
    color: #333;
}

.empty-state p {
    margin: 0;
    color: #999;
}

/* 哈希值样式 */
.hash-value {
    font-family: 'Courier New', monospace;
    font-size: 12px;
    color: #666;
    word-break: break-all;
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
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.3);
    width: 90%;
    max-width: 600px;
    max-height: 80vh;
    overflow-y: auto;
}

.modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 20px;
    border-bottom: 1px solid #e0e0e0;
    background: #f9fafb;
    border-radius: 10px 10px 0 0;
}

.modal-header h2 {
    font-size: 18px;
    font-weight: 600;
    color: #333;
    margin: 0;
}

.close-btn {
    background: #f0f0f0;
    border: 1px solid #e0e0e0;
    border-radius: 50%;
    font-size: 18px;
    cursor: pointer;
    color: #666;
    transition: all 0.3s ease;
    padding: 0;
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
}

.close-btn:hover {
    background: #e0e0e0;
    color: #333;
}

.modal-body {
    padding: 20px;
}

.application-info {
    margin-bottom: 20px;
}

.modal-footer {
    padding: 20px;
    border-top: 1px solid #e0e0e0;
    display: flex;
    justify-content: flex-end;
}

/* 成功按钮 */
.btn-success {
    background: linear-gradient(135deg, #27ae60 0%, #2ecc71 100%);
    color: white;
}

/* 危险按钮 */
.btn-danger {
    background: linear-gradient(135deg, #e74c3c 0%, #c0392b 100%);
    color: white;
}
</style>