<template>
    <div>
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>仪表盘</h1>
        </div>

        <!-- 统计卡片 -->
        <div class="stats-grid">
            <div class="stat-card">
                <div class="icon properties">🏠</div>
                <h3>我的房源</h3>
                <div class="value">{{ stats.totalProperties }}</div>
            </div>
            <div class="stat-card">
                <div class="icon rent">💳</div>
                <h3>本月收入</h3>
                <div class="value">{{ stats.monthlyIncome }}</div>
            </div>
            <div class="stat-card">
                <div class="icon tenants">👥</div>
                <h3>当前房客</h3>
                <div class="value">{{ stats.currentTenants }}</div>
            </div>
        </div>

        <!-- 最近交易 -->
        <div class="recent-transactions">
            <h3>最近交易</h3>
            <div v-if="loading" class="loading">加载中...</div>
            <div v-else>
                <div v-for="transaction in transactions" :key="transaction.id" class="transaction-item">
                    <div class="transaction-info">
                        <div :class="['transaction-icon', transaction.type]">{{ transaction.icon }}</div>
                        <div class="transaction-details">
                            <h4>{{ transaction.type === 'rent' ? '租金支付' : '押金' }}</h4>
                            <p>{{ transaction.details }}</p>
                            <p>{{ transaction.date }}</p>
                        </div>
                    </div>
                    <div class="transaction-amount positive">+{{ transaction.amount }}</div>
                </div>
                <div v-if="transactions.length === 0" class="no-transactions">
                    <p>暂无交易记录</p>
                </div>
            </div>
        </div>

        <!-- 房源状态 -->
        <div class="property-status">
            <h3>房源状态</h3>
            <div class="status-grid">
                <div class="status-item rented">
                    <div class="count">{{ stats.rentedProperties }}</div>
                    <div class="label">已出租</div>
                </div>
                <div class="status-item vacant">
                    <div class="count">{{ stats.vacantProperties }}</div>
                    <div class="label">空置</div>
                </div>
                <div class="status-item pending">
                    <div class="count">{{ stats.pendingProperties }}</div>
                    <div class="label">待审核</div>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';

// 统计数据
const stats = ref({
    totalProperties: 0,
    monthlyIncome: '¥0',
    currentTenants: 0,
    rentedProperties: 0,
    vacantProperties: 0,
    pendingProperties: 0
});

// 最近交易
const transactions = ref([]);
const loading = ref(false);

// 获取统计数据
const fetchStats = async () => {
    try {
        // 从localStorage获取用户信息
        const userInfo = localStorage.getItem('userInfo');
        if (!userInfo) return;

        const user = JSON.parse(userInfo);
        const landlordId = user.id;

        // 获取房源总数
        const propertiesResponse = await fetch('http://localhost:8080/api/properties');
        if (propertiesResponse.ok) {
            const propertiesData = await propertiesResponse.json();
            if (propertiesData.code === 200 && propertiesData.data) {
                const landlordProperties = propertiesData.data.filter(p => p.landlord_id === landlordId);
                stats.value.totalProperties = landlordProperties.length;
                
                // 计算房源状态
                stats.value.rentedProperties = landlordProperties.filter(p => p.status === 'rented').length;
                stats.value.vacantProperties = landlordProperties.filter(p => p.status === 'published').length;
                stats.value.pendingProperties = landlordProperties.filter(p => p.status === 'pending').length;
                
                // 获取房东的房源ID列表
                const propertyIds = landlordProperties.map(p => p.id);
                
                // 获取用户信息
                const usersResponse = await fetch('http://localhost:8080/api/users');
                let users = [];
                if (usersResponse.ok) {
                    const usersData = await usersResponse.json();
                    if (usersData.code === 200 && usersData.data) {
                        users = usersData.data;
                    }
                }
                
                // 获取当前房客数和本月收入
                const leasesResponse = await fetch('http://localhost:8080/api/leases');
                if (leasesResponse.ok) {
                    const leasesData = await leasesResponse.json();
                    if (leasesData.code === 200 && leasesData.data) {
                        // 过滤出与当前房东相关的租赁合约
                        const landlordLeases = leasesData.data.filter(l => {
                            // 检查合约是否与房东的房源相关
                            return propertyIds.includes(l.property_id) || 
                                   propertyIds.includes(l.propertyId) ||
                                   (l.property_name && landlordProperties.some(p => p.name === l.property_name));
                        });
                        
                        // 计算活跃合约数作为当前房客数
                        const activeLeases = landlordLeases.filter(l => l.status === 'active');
                        stats.value.currentTenants = activeLeases.length;

                        // 计算本月收入
                        let monthlyIncome = 0;
                        activeLeases.forEach(lease => {
                            // 从租赁合约中获取租金信息
                            if (lease.rent_amount && lease.deposit_amount) {
                                // 假设是一年的合约，计算总金额（租金*12 + 押金）
                                const annualRent = parseFloat(lease.rent_amount) * 12;
                                const deposit = parseFloat(lease.deposit_amount);
                                monthlyIncome += annualRent + deposit;
                            } else if (lease.rent_amount) {
                                // 假设是一年的合约，计算总金额（租金*12）
                                monthlyIncome += parseFloat(lease.rent_amount) * 12;
                            } else if (lease.deposit_amount) {
                                monthlyIncome += parseFloat(lease.deposit_amount);
                            }
                        });
                        stats.value.monthlyIncome = `¥${monthlyIncome.toLocaleString()}`;
                    }
                }
            }
        }
    } catch (error) {
        console.error('获取统计数据失败:', error);
    }
};

// 获取最近交易
const fetchTransactions = async () => {
    loading.value = true;
    try {
        // 从localStorage获取用户信息
        const userInfo = localStorage.getItem('userInfo');
        if (!userInfo) {
            transactions.value = [];
            return;
        }

        const user = JSON.parse(userInfo);
        const landlordId = user.id;

        // 获取房东的房源
        const propertiesResponse = await fetch('http://localhost:8080/api/properties');
        if (propertiesResponse.ok) {
            const propertiesData = await propertiesResponse.json();
            if (propertiesData.code === 200 && propertiesData.data) {
                const landlordProperties = propertiesData.data.filter(p => p.landlord_id === landlordId);
                const propertyIds = landlordProperties.map(p => p.id);
                
                // 获取用户信息
                const usersResponse = await fetch('http://localhost:8080/api/users');
                let users = [];
                if (usersResponse.ok) {
                    const usersData = await usersResponse.json();
                    if (usersData.code === 200 && usersData.data) {
                        users = usersData.data;
                    }
                }
                
                // 获取租赁合约数据作为交易记录
                const leasesResponse = await fetch('http://localhost:8080/api/leases');
                if (leasesResponse.ok) {
                    const leasesData = await leasesResponse.json();
                    if (leasesData.code === 200 && leasesData.data) {
                        // 过滤出与当前房东相关的租赁合约
                        const landlordLeases = leasesData.data.filter(l => {
                            return propertyIds.includes(l.property_id) || 
                                   propertyIds.includes(l.propertyId) ||
                                   (l.property_name && landlordProperties.some(p => p.name === l.property_name));
                        });
                        
                        // 转换租赁合约为交易记录
                        transactions.value = landlordLeases.map((lease, index) => {
                            // 确定交易类型和金额
                            const type = 'rent';
                            let amount = '¥0';
                            if (lease.rent_amount && lease.deposit_amount) {
                                // 假设是一年的合约，计算总金额（租金*12 + 押金）
                                const annualRent = parseFloat(lease.rent_amount) * 12;
                                const deposit = parseFloat(lease.deposit_amount);
                                amount = `¥${(annualRent + deposit).toLocaleString()}`;
                            } else if (lease.rent_amount) {
                                // 假设是一年的合约，计算总金额（租金*12）
                                amount = `¥${(parseFloat(lease.rent_amount) * 12).toLocaleString()}`;
                            } else if (lease.deposit_amount) {
                                amount = `¥${parseFloat(lease.deposit_amount).toLocaleString()}`;
                            }
                            
                            // 使用合约的创建日期或开始日期
                            let dateString = '未知日期';
                            if (lease.start_date) {
                                // 只显示日期部分，去掉时间
                                if (lease.start_date.includes('T')) {
                                    dateString = lease.start_date.split('T')[0];
                                } else {
                                    dateString = lease.start_date;
                                }
                            }
                            
                            // 获取租客信息
                            let tenantInfo = '未知租客';
                            if (lease.tenant_id) {
                                const tenant = users.find(u => u.id === lease.tenant_id);
                                if (tenant && tenant.username) {
                                    tenantInfo = tenant.username;
                                } else {
                                    tenantInfo = `租客${lease.tenant_id}`;
                                }
                            }
                            
                            // 获取房源信息
                            let propertyInfo = '未知房源';
                            if (lease.property_title) {
                                propertyInfo = lease.property_title;
                            } else if (lease.property_id) {
                                const property = landlordProperties.find(p => p.id === lease.property_id);
                                if (property && property.name) {
                                    propertyInfo = property.name;
                                } else {
                                    propertyInfo = `房源${lease.property_id}`;
                                }
                            }
                            
                            return {
                                id: index + 1,
                                type: type,
                                icon: '💳',
                                details: `租客：${tenantInfo} | 房源：${propertyInfo}`,
                                date: dateString,
                                amount: amount
                            };
                        }).slice(0, 3); // 只显示最近3条
                    }
                }
            }
        }
    } catch (error) {
        console.error('获取最近交易失败:', error);
        transactions.value = [];
    } finally {
        loading.value = false;
    }
};

// 组件挂载时获取数据
onMounted(() => {
    fetchStats();
    fetchTransactions();
});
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

/* 统计卡片 */
.stats-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 20px;
    margin-bottom: 30px;
}

.stat-card {
    background: #ffffff;
    padding: 25px;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    transition: all 0.3s ease;
}

.stat-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.15);
}

.stat-card .icon {
    width: 50px;
    height: 50px;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 20px;
    margin-bottom: 15px;
}

.stat-card .icon.properties {
    background: rgba(79, 172, 254, 0.1);
    color: #4facfe;
}

.stat-card .icon.rent {
    background: rgba(102, 191, 171, 0.1);
    color: #66bfab;
}

.stat-card .icon.tenants {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.stat-card .icon.contracts {
    background: rgba(255, 99, 132, 0.1);
    color: #ff6384;
}

.stat-card h3 {
    font-size: 14px;
    font-weight: 500;
    color: #666;
    margin-bottom: 10px;
}

.stat-card .value {
    font-size: 24px;
    font-weight: 600;
    color: #333;
}

.stat-card .change {
    font-size: 12px;
    margin-top: 5px;
}

.stat-card .change.positive {
    color: #27ae60;
}

.stat-card .change.negative {
    color: #e74c3c;
}

/* 最近交易 */
.recent-transactions {
    background: #ffffff;
    padding: 25px;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    margin-bottom: 30px;
}

.recent-transactions h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 20px;
    color: #333;
}

.transaction-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 15px 0;
    border-bottom: 1px solid #e0e0e0;
}

.transaction-item:last-child {
    border-bottom: none;
}

.transaction-info {
    display: flex;
    align-items: center;
    gap: 15px;
}

.transaction-icon {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
}

.transaction-icon.rent {
    background: rgba(102, 191, 171, 0.1);
    color: #66bfab;
}

.transaction-icon.deposit {
    background: rgba(79, 172, 254, 0.1);
    color: #4facfe;
}

.transaction-details h4 {
    font-size: 14px;
    font-weight: 600;
    margin-bottom: 5px;
}

.transaction-details p {
    font-size: 12px;
    color: #666;
}

.transaction-amount {
    font-size: 16px;
    font-weight: 600;
}

.transaction-amount.positive {
    color: #27ae60;
}

/* 房源状态 */
.property-status {
    background: #ffffff;
    padding: 25px;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.property-status h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 20px;
    color: #333;
}

.status-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 20px;
}

.status-item {
    text-align: center;
    padding: 20px;
    border-radius: 8px;
    background: #f8f9fa;
}

.status-item .count {
    font-size: 24px;
    font-weight: 600;
    margin-bottom: 5px;
}

.status-item .label {
    font-size: 14px;
    color: #666;
}

.status-item.rented {
    background: rgba(39, 174, 96, 0.1);
}

.status-item.vacant {
    background: rgba(255, 159, 64, 0.1);
}

.status-item.pending {
    background: rgba(231, 76, 60, 0.1);
}

/* 加载状态 */
.loading {
    text-align: center;
    padding: 20px;
    color: #999;
}

/* 无交易记录 */
.no-transactions {
    text-align: center;
    padding: 20px;
    color: #999;
}
</style>