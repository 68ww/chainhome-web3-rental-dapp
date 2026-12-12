<template>
    <div class="container">
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>租赁管理</h1>
        </div>

        <!-- 标签页 -->
        <div class="tabs">
            <button class="tab-btn" :class="{ active: activeTab === 'contracts' }" @click="activeTab = 'contracts'">
                租赁合同
            </button>
            <button class="tab-btn" :class="{ active: activeTab === 'applications' }"
                @click="activeTab = 'applications'">
                租赁申请
            </button>
        </div>

        <!-- 租赁合同内容 -->
        <div v-if="activeTab === 'contracts'" class="lease-management">
            <div class="search-box">
                <input type="text" v-model="contractSearch" placeholder="搜索租赁合同...">
                <select v-model="contractStatus" @change="fetchContracts">
                    <option value="all">所有状态</option>
                    <option value="active">已生效</option>
                    <option value="pending">待生效</option>
                    <option value="expired">已到期</option>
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
                <p>您还没有任何租赁合同</p>
            </div>

            <!-- 合同列表 -->
            <div v-else class="lease-table">
                <table>
                    <thead>
                        <tr>
                            <th>合同编号</th>
                            <th>房源信息</th>
                            <th>房东</th>
                            <th>租赁期限</th>
                            <th>租金</th>
                            <th>状态</th>
                            <th>操作</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr v-for="contract in paginatedContracts" :key="contract.id">
                            <td>LC{{ contract.id.toString().padStart(6, '0') }}</td>
                            <td>{{ contract.property_title || '房源 #' + contract.property_id }}</td>
                            <td>{{ contract.landlord_username || '房东' }}</td>
                            <td>{{ formatDateOnly(contract.start_date) }} 至 {{ formatDateOnly(contract.end_date) }}</td>
                            <td>¥{{ contract.rent_amount }}/月</td>
                            <td>
                                <span :class="{
                                    'status-badge': true,
                                    'status-active': contract.status === 'active',
                                    'status-pending': contract.status === 'pending',
                                    'status-expired': contract.status === 'expired',
                                    'status-terminated': contract.status === 'terminated'
                                }">
                                    {{ getContractStatusText(contract.status) }}
                                </span>
                            </td>
                            <td>
                                <button class="btn btn-sm btn-primary"
                                    @click="viewContractDetail(contract)">查看详情</button>
                                <button v-if="contract.status === 'pending'" class="btn btn-sm btn-secondary"
                                    @click="openPaymentModal(contract)">支付租金和押金</button>
                                <button v-if="contract.status === 'active'" class="btn btn-sm btn-danger"
                                    @click="handleTerminateLease(contract)">退租</button>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <div v-if="!contractLoading && filteredContracts.length > 0" class="pagination">
                <button class="page-btn" @click="contractCurrentPage > 1 && (contractCurrentPage--, fetchContracts())" :disabled="contractCurrentPage === 1">上一页</button>
                <button 
                    v-for="page in contractTotalPages" 
                    :key="page"
                    class="page-btn" 
                    :class="{ 'active': contractCurrentPage === page }"
                    @click="contractCurrentPage = page; fetchContracts()"
                >
                    {{ page }}
                </button>
                <button class="page-btn" @click="contractCurrentPage < contractTotalPages && (contractCurrentPage++, fetchContracts())" :disabled="contractCurrentPage === contractTotalPages">下一页</button>
            </div>
        </div>

        <!-- 租赁申请内容 -->
        <div v-if="activeTab === 'applications'" class="lease-management">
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
                <p>您还没有提交过租赁申请</p>
            </div>

            <!-- 申请列表 -->
            <div v-else class="lease-table">
                <table>
                    <thead>
                        <tr>
                            <th>申请编号</th>
                            <th>房源信息</th>
                            <th>租赁期限</th>
                            <th>入住时间</th>
                            <th>申请时间</th>
                            <th>状态</th>
                            <th>操作</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr v-for="app in paginatedApplications" :key="app.id">
                            <td>RA{{ app.id.toString().padStart(6, '0') }}</td>
                            <td>{{ app.property_title || '未知房源' }}</td>
                            <td>{{ app.lease_term }}个月</td>
                            <td>{{ formatDateOnly(app.move_in_date) }}</td>
                            <td>{{ formatDate(app.created_at) }}</td>
                            <td>
                                <span :class="{
                                    'status-badge': true,
                                    'status-pending': app.status === 'pending',
                                    'status-approved': app.status === 'approved',
                                    'status-rejected': app.status === 'rejected',
                                    'status-cancelled': app.status === 'cancelled'
                                }">
                                    {{ getStatusText(app.status) }}
                                </span>
                            </td>
                            <td>
                                <button class="btn btn-sm btn-primary" @click="viewApplicationDetail(app)">查看详情</button>
                                <button v-if="app.status === 'pending'" class="btn btn-sm btn-danger"
                                    @click="cancelApplication(app)">撤销申请</button>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <div v-if="!loading && filteredApplications.length > 0" class="pagination">
                <button class="page-btn" @click="applicationCurrentPage > 1 && (applicationCurrentPage--, fetchApplications())" :disabled="applicationCurrentPage === 1">上一页</button>
                <button 
                    v-for="page in applicationTotalPages" 
                    :key="page"
                    class="page-btn" 
                    :class="{ 'active': applicationCurrentPage === page }"
                    @click="applicationCurrentPage = page; fetchApplications()"
                >
                    {{ page }}
                </button>
                <button class="page-btn" @click="applicationCurrentPage < applicationTotalPages && (applicationCurrentPage++, fetchApplications())" :disabled="applicationCurrentPage === applicationTotalPages">下一页</button>
            </div>
        </div>

        <!-- 合同详情弹窗 -->
        <div class="modal-overlay" v-if="showModal" @click="showModal = false">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>合同详情</h2>
                    <button class="close-btn" @click="showModal = false">×</button>
                </div>
                <div class="modal-body">
                    <div v-if="selectedContract" class="contract-info">
                        <div class="info-item">
                            <label>合同编号：</label>
                            <span>LC{{ selectedContract.id.toString().padStart(6, '0') }}</span>
                        </div>
                        <div class="info-item">
                            <label>房源信息：</label>
                            <span>{{ selectedContract.property_title || '房源 #' + selectedContract.property_id }}</span>
                        </div>
                        <div class="info-item">
                            <label>房东：</label>
                            <span>{{ selectedContract.landlord_username || '房东' }}</span>
                        </div>
                        <div class="info-item">
                            <label>租客：</label>
                            <span>{{ username }}</span>
                        </div>
                        <div class="info-item">
                            <label>租赁期限：</label>
                            <span>{{ formatDateOnly(selectedContract.start_date) }} 至 {{
                                formatDateOnly(selectedContract.end_date) }}</span>
                        </div>
                        <div class="info-item">
                            <label>租金：</label>
                            <span>¥{{ selectedContract.rent_amount }}/月</span>
                        </div>
                        <div class="info-item">
                            <label>押金：</label>
                            <span>¥{{ selectedContract.deposit_amount }}</span>
                        </div>
                        <div class="info-item">
                            <label>支付方式：</label>
                            <span>押一付一</span>
                        </div>
                        <div class="info-item">
                            <label>合同状态：</label>
                            <span :class="{
                                'status-badge': true,
                                'status-active': selectedContract.status === 'active',
                                'status-pending': selectedContract.status === 'pending',
                                'status-expired': selectedContract.status === 'expired',
                                'status-terminated': selectedContract.status === 'terminated'
                            }">
                                {{ getContractStatusText(selectedContract.status) }}
                            </span>
                        </div>
                        <div class="info-item">
                            <label>签订日期：</label>
                            <span>{{ formatDate(selectedContract.created_at) }}</span>
                        </div>
                        <div class="info-item">
                            <label>区块链交易：</label>
                            <span class="hash-value">{{ selectedContract.transaction_hash || '未上链' }}</span>
                        </div>
                        <div class="info-item">
                            <label>合同声明：</label>
                            <div class="contract-declaration">
                                <p>1. 乙方按实际租赁期限支付对应租金，无论租期长短，均仅需支付1个月租金作为押金。</p>
                                <p>2. 合同期满，乙方结清所有费用且房屋无损，甲方全额无息退还押金。</p>
                                <p>3. 合同期内乙方单方提前退租，属违约行为，已付租金及押金均不予退还。</p>
                            </div>
                        </div>
                    </div>
                    <div class="contract-actions">
                        <button class="btn btn-primary" @click="downloadContract(selectedContract)">下载合同</button>
                    </div>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="showModal = false">关闭</button>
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
                            <label>申请编号：</label>
                            <span>RA{{ selectedApplication.id.toString().padStart(6, '0') }}</span>
                        </div>
                        <div class="info-item">
                            <label>房源信息：</label>
                            <span>{{ selectedApplication.property_title || '未知房源' }}</span>
                        </div>
                        <div class="info-item">
                            <label>租赁期限：</label>
                            <span>{{ selectedApplication.lease_term }}个月</span>
                        </div>
                        <div class="info-item">
                            <label>入住时间：</label>
                            <span>{{ formatDateOnly(selectedApplication.move_in_date) }}</span>
                        </div>
                        <div class="info-item">
                            <label>特殊需求：</label>
                            <span>{{ selectedApplication.notes || '无' }}</span>
                        </div>
                        <div class="info-item">
                            <label>申请时间：</label>
                            <span>{{ formatDate(selectedApplication.created_at) }}</span>
                        </div>
                        <div class="info-item">
                            <label>申请状态：</label>
                            <span :class="{
                                'status-badge': true,
                                'status-pending': selectedApplication.status === 'pending',
                                'status-approved': selectedApplication.status === 'approved',
                                'status-rejected': selectedApplication.status === 'rejected',
                                'status-cancelled': selectedApplication.status === 'cancelled'
                            }">
                                {{ getStatusText(selectedApplication.status) }}
                            </span>
                        </div>
                        <div class="info-item">
                            <label>区块链交易：</label>
                            <span class="hash-value">{{ selectedApplication.transaction_hash || '未上链' }}</span>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="showApplicationModal = false">关闭</button>
                </div>
            </div>
        </div>

        <!-- 支付模态框 -->
        <div class="modal-overlay" v-if="showPaymentModal" @click="showPaymentModal = false">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>支付租金和押金</h2>
                    <button class="close-btn" @click="showPaymentModal = false">×</button>
                </div>
                <div class="modal-body">
                    <div v-if="selectedContractForPayment" class="payment-info">
                        <div class="info-item">
                            <label>合同编号：</label>
                            <span>LC{{ selectedContractForPayment.id.toString().padStart(6, '0') }}</span>
                        </div>
                        <div class="info-item">
                            <label>房源信息：</label>
                            <span>{{ selectedContractForPayment.property_title || '房源 #' +
                                selectedContractForPayment.property_id }}</span>
                        </div>
                        <div class="info-item">
                            <label>房东：</label>
                            <span>{{ selectedContractForPayment.landlord_username || '房东' }}</span>
                        </div>
                        <div class="info-item">
                            <label>租金：</label>
                            <span>¥{{ selectedContractForPayment.rent_amount }}/月</span>
                        </div>
                        <div class="info-item">
                            <label>押金：</label>
                            <span>¥{{ selectedContractForPayment.deposit_amount }}</span>
                        </div>
                        <div class="info-item">
                            <label>租赁期限：</label>
                            <span>{{ selectedContractForPayment.lease_term || 12 }}个月</span>
                        </div>
                        <div class="info-item total-amount">
                            <label>总金额：</label>
                            <span>¥{{ ((selectedContractForPayment.rent_amount * (selectedContractForPayment.lease_term
                                || 12)) + selectedContractForPayment.deposit_amount).toFixed(2) }}</span>
                        </div>
                        <div class="info-item">
                            <label>支付方式：</label>
                            <span>以太坊 (ETH)</span>
                        </div>
                        <div class="info-item">
                            <label>当前钱包：</label>
                            <span class="hash-value">{{ currentAccount.value }}</span>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="showPaymentModal = false">取消</button>
                    <button class="btn btn-success" @click="processPayment">确认支付</button>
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

// 用户信息
const username = ref('租客');
const showModal = ref(false);

// 标签页状态
const activeTab = ref('contracts');

// 租赁合同相关数据
const contracts = ref([]);
const contractLoading = ref(false);
const contractStatus = ref('all');
const contractSearch = ref('');
const contractCurrentPage = ref(1);
const contractPageSize = ref(5);
const selectedContract = ref(null);

// 支付相关数据
const showPaymentModal = ref(false);
const selectedContractForPayment = ref(null);
const leaseContract = ref(null);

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
                (contract.landlord_username && contract.landlord_username.toLowerCase().includes(searchTerm)) ||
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

        if (userId.value) {
            if (hasParams) {
                url += `&tenant_id=${userId.value}`;
            } else {
                url += `?tenant_id=${userId.value}`;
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
            await loadLeaseContract();
        }
        
        // 检查PropertyContract是否已加载
        if (!propertyContract.value) {
            await loadPropertyContract();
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

// 组件挂载时获取用户信息和列表
onMounted(async () => {
    // 从localStorage获取用户信息
    const userInfo = localStorage.getItem('userInfo');
    if (userInfo) {
        try {
            const user = JSON.parse(userInfo);
            username.value = user.username;
        } catch (error) {
            console.error('解析用户信息失败:', error);
        }
    }

    // 加载智能合约
    await loadContracts();

    // 加载租赁申请列表
    fetchApplications();

    // 加载租赁合同列表
    await fetchContracts();
    
    // 检查合同是否到期
    setTimeout(checkLeaseExpiration, 1000);
});

// 获取租赁申请列表
const fetchApplications = async () => {
    loading.value = true;
    try {
        let url = 'http://localhost:8080/api/rental-applications';
        if (applicationStatus.value !== 'all') {
            url += `?status=${applicationStatus.value}`;
        }

        const response = await fetch(url);
        if (!response.ok) {
            throw new Error('获取租赁申请列表失败');
        }

        const data = await response.json();
        if (data.code === 200) {
            // 过滤当前用户的申请
            if (userId.value) {
                applications.value = (data.data || []).filter(app => app.tenant_id === userId.value);
            } else {
                applications.value = data.data || [];
            }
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
    showModal.value = true;
};

// 下载合同
const downloadContract = (contract) => {
    if (!contract) return;
    
    // 生成合同内容
    const contractContent = `
租赁合同

合同编号：LC${contract.id.toString().padStart(6, '0')}

一、合同双方
甲方（房东）：${contract.landlord_username || '房东'}
乙方（租客）：${username.value}

二、房源信息
房源标题：${contract.property_title || '房源 #' + contract.property_id}

三、租赁期限
租赁期限：${formatDateOnly(contract.start_date)} 至 ${formatDateOnly(contract.end_date)}

四、租金与押金
租金：¥${contract.rent_amount}/月
押金：¥${contract.deposit_amount}

五、合同声明
1. 租赁支付方式：押一付一，押金为1个月租金；租金按实际租赁时长一次性支付（租1个月付1个月租金、租3个月付3个月租金、租12个月付12个月租金），先付后用。

2. 合同到期退租：乙方结清租赁期内全部费用、房屋及设施无损坏，甲方在收房后3个工作日内，将押金全额无息退还乙方。

3. 合同期内乙方单方提前退租，属违约行为，已付租金及押金均不予退还。

六、合同状态
合同状态：${getContractStatusText(contract.status)}

七、签订日期
签订日期：${formatDate(contract.created_at)}

八、区块链交易
交易哈希：${contract.transaction_hash || '未上链'}
    `;
    
    // 创建Blob对象
    const blob = new Blob([contractContent], { type: 'text/plain' });
    
    // 创建下载链接
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `租赁合同_LC${contract.id.toString().padStart(6, '0')}.txt`;
    
    // 触发下载
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    
    // 释放URL对象
    URL.revokeObjectURL(url);
};

// 处理退租
const handleTerminateLease = async (contract) => {
    if (!contract) return;
    
    try {
        // 检查LeaseContract是否已加载
        if (!leaseContract.value) {
            await loadLeaseContract();
        }
        
        // 从智能合约获取租客地址（支付ETH的钱包地址）
        const leaseInfo = await leaseContract.value.methods.getLease(contract.id).call();
        const tenantAddress = leaseInfo.tenant;
        console.log('从智能合约获取的租客地址:', tenantAddress);
        
        // 检查当前钱包地址是否与支付ETH的钱包地址相同
        if (currentAccount.value.toLowerCase() !== tenantAddress.toLowerCase()) {
            alert('请使用支付租金的钱包退租');
            return;
        }
        
        // 弹出退租确认提示
        if (!confirm('合同未到期提前退租属于违约，不退还租金和押金。确定要退租吗？')) {
            return;
        }
        
        // 调用智能合约终止合同
        const terminateTx = await leaseContract.value.methods.terminateLease(contract.id).send({
            from: currentAccount.value,
            gas: 3000000
        });
        console.log('链上合同状态更新成功:', terminateTx);
        
        // 更新数据库中合同状态
        const response = await fetch('/api/leases/update-status', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                id: contract.id,
                status: 'terminated'
            })
        });
        
        if (!response.ok) {
            throw new Error('更新合同状态失败');
        }
        
        const result = await response.json();
        console.log('更新合同状态成功:', result);
        
        // 检查PropertyContract是否已加载
        if (!propertyContract.value) {
            await loadPropertyContract();
        }
        
        // 更新链上房源状态为空置
        const updatePropertyTx = await propertyContract.value.methods.updatePropertyStatus(contract.property_id, 1).send({
            from: currentAccount.value,
            gas: 3000000
        });
        console.log('链上房源状态更新成功:', updatePropertyTx);
        
        // 更新数据库中房源状态
        try {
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
                try {
                    const propertyResult = await propertyResponse.json();
                    console.log('更新房源状态成功:', propertyResult);
                } catch (jsonError) {
                    console.error('解析房源状态响应失败:', jsonError);
                    // 即使解析失败，也继续执行，因为链上状态已经更新
                }
            } else {
                console.error('更新房源状态失败，状态码:', propertyResponse.status);
                // 即使API调用失败，也继续执行，因为链上状态已经更新
            }
        } catch (error) {
            console.error('更新房源状态时发生错误:', error);
            // 即使发生错误，也继续执行，因为链上状态已经更新
        }
        
        // 刷新合同列表
        await fetchContracts();
        
        // 显示成功提示
        alert('退租成功');
        
    } catch (error) {
        console.error('退租失败:', error);
        alert('退租失败，请重试');
    }
};

// 打开支付模态框
const openPaymentModal = (contract) => {
    // 检查当前钱包地址是否与房源发布者的钱包地址相同
    if (web3.value && currentAccount.value) {
        // 这里需要从后端获取房源的发布者钱包地址
        // 假设contract对象中包含landlord_wallet字段
        if (contract.landlord_wallet) {
            const currentAddress = currentAccount.value.toLowerCase();
            const landlordAddress = contract.landlord_wallet.toLowerCase();

            if (currentAddress === landlordAddress) {
                alert('不能使用发布房源的钱包支付租金和押金，请在导航栏切换其他钱包');
                return;
            }
        }
    }

    selectedContractForPayment.value = contract;
    showPaymentModal.value = true;
};

// 处理支付
const processPayment = async () => {
    if (!selectedContractForPayment.value || !web3.value || !currentAccount.value) {
        alert('请先连接区块链钱包！');
        return;
    }

    try {
        const contract = selectedContractForPayment.value;

        // 计算总金额（租金 × 租期 + 押金）
        const totalAmount = (contract.rent_amount * (contract.lease_term || 12)) + contract.deposit_amount;

        // 转换为wei
        const totalAmountWei = web3.value.utils.toWei(totalAmount.toString(), 'ether');

        // 这里需要获取房东的钱包地址
        // 假设contract对象中包含landlord_wallet字段
        const landlordAddress = contract.landlord_wallet;
        
        // 检查房东钱包地址是否存在
        if (!landlordAddress) {
            throw new Error('房东钱包地址不存在，无法支付');
        }

        // 执行支付
        const paymentResult = await web3.value.eth.sendTransaction({
            from: currentAccount.value,
            to: landlordAddress,
            value: totalAmountWei,
            gas: 21000
        });

        console.log('支付成功:', paymentResult);

        // 更新链上合同状态为已生效
        if (leaseContract.value) {
            try {
                await leaseContract.value.methods
                    .activateLease(contract.id)
                    .send({
                        from: currentAccount.value,
                        gas: 3000000
                    });
                console.log('链上合同状态更新成功');
            } catch (error) {
                console.error('更新链上合同状态失败:', error);
                // 继续执行，不中断流程
            }
        }

        // 调用后端API更新合同状态
        const response = await fetch('http://localhost:8080/api/leases/update-status', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                id: contract.id,
                status: 'active'
            })
        });

        if (!response.ok) {
            throw new Error('更新合同状态失败');
        }

        const result = await response.json();
        console.log('更新合同状态成功:', result);

        // 刷新合同列表
        await fetchContracts();

        // 关闭支付模态框
        showPaymentModal.value = false;
        selectedContractForPayment.value = null;

        // 显示成功提示
        alert('支付成功！合同状态已更新为已生效');
    } catch (error) {
        console.error('支付失败:', error);
        alert('支付失败，请重试！');
    }
};

// 撤销申请
const cancelApplication = async (application) => {
    if (!confirm('确定要撤销该租赁申请吗？')) {
        return;
    }

    try {
        // 1. 更新链上状态
        if (web3 && web3.value && currentAccount.value && propertyContract.value && rentalApplicationContract.value) {
            // 更新链上申请状态为已撤销
            try {
                await rentalApplicationContract.value.methods
                    .updateApplicationStatus(application.id, 3) // 3 表示 Cancelled 状态
                    .send({
                        from: currentAccount.value,
                        gas: 3000000
                    });
                console.log('链上申请状态更新成功');
            } catch (error) {
                console.error('更新链上申请状态失败:', error);
                // 检查是否是因为钱包地址不匹配导致的错误
                if (error.message.includes('revert') || error.message.includes('sender')) {
                    alert('请用发起申请的钱包撤销申请');
                    return;
                }
                // 继续执行，不中断流程
            }

            // 更新链上房源状态为已发布（空置）
            try {
                await propertyContract.value.methods
                    .updatePropertyStatus(application.property_id, 1) // 1 表示 Published 状态
                    .send({
                        from: currentAccount.value,
                        gas: 3000000
                    });
                console.log('链上房源状态更新成功');
            } catch (error) {
                console.error('更新链上房源状态失败:', error);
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
                status: 'cancelled'
            })
        });

        if (!response.ok) {
            throw new Error('撤销申请失败');
        }

        const result = await response.json();
        console.log('撤销申请成功:', result);

        // 3. 刷新申请列表
        await fetchApplications();

        // 4. 显示成功提示
        alert('撤销申请成功！\n\n链上状态：房源已更新为空置\n数据库状态：申请已更新为已撤销，房源已更新为空置');
    } catch (error) {
        console.error('撤销申请失败:', error);
        // 检查是否是因为钱包地址不匹配导致的错误
        if (error.message.includes('revert') || error.message.includes('sender')) {
            alert('请用发起申请的钱包撤销申请');
            return;
        }
        alert('撤销申请失败，请重试！');
    }
};
</script>

<style scoped>
.container {
    max-width: 1200px;
    margin: 0 auto;
    padding: 20px;
}

/* 页面标题 */
.page-header {
    margin-bottom: 30px;
}

.page-header h1 {
    font-size: 1.5rem;
    font-weight: 700;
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
    color: #4facfe;
}

.tab-btn.active {
    color: #4facfe;
    border-bottom-color: #4facfe;
    font-weight: 600;
}

/* 租赁管理 */
.lease-management {
    background: #ffffff;
    border-radius: 15px;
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
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    color: white;
}

.btn-secondary {
    background: #f5f7fa;
    color: #333;
    border: 1px solid #e0e0e0;
}

.btn-success {
    background: #28a745;
    color: white;
}

.total-amount {
    font-weight: bold;
    font-size: 16px;
    margin-top: 20px;
    padding-top: 20px;
    border-top: 1px solid #e0e0e0;
}

.btn-sm {
    padding: 5px 10px;
    font-size: 12px;
}

/* 租赁表格 */
.lease-table {
    margin-bottom: 20px;
    overflow-x: auto;
}

.lease-table table {
    width: 100%;
    border-collapse: collapse;
}

.lease-table th,
.lease-table td {
    padding: 12px;
    text-align: left;
    border-bottom: 1px solid #e0e0e0;
}

.lease-table th {
    background: #f5f7fa;
    font-weight: 600;
    color: #333;
}

.lease-table tr:hover {
    background: #f8f9fa;
}

.status-badge {
    padding: 4px 12px;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 500;
}

.status-active {
    background: #e6f7ee;
    color: #0e9f6e;
}

.status-pending {
    background: #f0f8ff;
    color: #3a86ff;
}

.status-expired {
    background: #fff2e8;
    color: #ff5a1f;
}

.status-terminated {
    background: #ffebee;
    color: #e53935;
}

.status-approved {
    background: #e6f7ee;
    color: #0e9f6e;
}

.status-rejected {
    background: #ffebee;
    color: #e53935;
}

.status-cancelled {
    background: #fff3e0;
    color: #ff9800;
}

/* 分页 */
.pagination {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 5px;
    margin-top: 20px;
    padding-top: 20px;
    border-top: 1px solid #e0e0e0;
}

.page-btn {
    padding: 8px 16px;
    border: 1px solid #e0e0e0;
    background: white;
    border-radius: 6px;
    font-size: 0.9rem;
    color: #666;
    cursor: pointer;
    transition: all 0.3s ease;
}

.page-btn:hover:not(:disabled) {
    border-color: #4facfe;
    color: #4facfe;
}

.page-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
}

.page-btn.active {
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    color: white;
    border-color: #4facfe;
}

/* 弹窗 */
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
    border-radius: 15px;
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
    border-radius: 15px 15px 0 0;
}

.modal-header h2 {
    font-size: 1.25rem;
    font-weight: 700;
    color: #333;
    margin: 0;
}

.close-btn {
    background: #f0f0f0;
    border: 1px solid #e0e0e0;
    border-radius: 50%;
    font-size: 1.5rem;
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
    transform: translateY(-1px);
    box-shadow: 0 2px 5px rgba(0, 0, 0, 0.1);
}

.modal-body {
    padding: 30px;
}

.contract-info {
    margin-bottom: 20px;
}

.info-item {
    display: flex;
    margin-bottom: 15px;
}

.info-item label {
    width: 120px;
    font-weight: 500;
    color: #666;
}

.info-item span {
    flex: 1;
    color: #333;
}

.contract-actions {
    display: flex;
    gap: 10px;
    margin-top: 20px;
}

.modal-footer {
    padding: 20px;
    border-top: 1px solid #e0e0e0;
    display: flex;
    justify-content: flex-end;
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
    border-top: 4px solid #4facfe;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 16px;
}

@keyframes spin {
    0% {
        transform: rotate(0deg);
    }

    100% {
        transform: rotate(360deg);
    }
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

/* 申请详情 */
.application-info {
    margin-bottom: 20px;
}

.hash-value {
    font-family: 'Courier New', monospace;
    font-size: 12px;
    color: #666;
    word-break: break-all;
}

.contract-declaration {
    flex: 1;
    color: #333;
    line-height: 1.5;
}

.contract-declaration p {
    margin: 5px 0;
}
</style>