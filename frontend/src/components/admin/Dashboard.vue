<template>
    <div>
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>仪表盘</h1>
        </div>

        <!-- 统计卡片 -->
        <div class="stats-grid">
            <div class="stat-card">
                <div class="icon users">👥</div>
                <h3>总用户数</h3>
                <div class="value">{{ stats.totalUsers }}</div>
            </div>
            <div class="stat-card">
                <div class="icon properties">🏠</div>
                <h3>总房源数</h3>
                <div class="value">{{ stats.totalProperties }}</div>
            </div>
            <div class="stat-card">
                <div class="icon transactions">💳</div>
                <h3>总交易数</h3>
                <div class="value">{{ stats.totalTransactions }}</div>
            </div>
        </div>

        <!-- 最近活动 -->
        <div class="activity-section">
            <h3>最近活动</h3>
            <div v-if="loading" class="loading">加载中...</div>
            <ul v-else class="activity-list">
                <li v-for="activity in activities" :key="activity.id" class="activity-item">
                    <div :class="['activity-icon', activity.type]">{{ activity.icon }}</div>
                    <div class="activity-content">
                        <p>{{ activity.content }}</p>
                        <div class="activity-time">{{ activity.time }}</div>
                    </div>
                </li>
                <li v-if="activities.length === 0" class="activity-item">
                    <p>暂无活动记录</p>
                </li>
            </ul>
        </div>
    </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';

// 统计数据
const stats = ref({
    totalUsers: 0,
    totalProperties: 0,
    totalTransactions: 0
});

// 最近活动
const activities = ref([]);
const loading = ref(false);

// 获取统计数据
const fetchStats = async () => {
    try {
        // 模拟获取用户总数
        const usersResponse = await fetch('http://localhost:8080/api/users');
        if (usersResponse.ok) {
            const usersData = await usersResponse.json();
            if (usersData.code === 200 && usersData.data) {
                stats.value.totalUsers = usersData.data.length;
            }
        }

        // 模拟获取房源总数
        const propertiesResponse = await fetch('http://localhost:8080/api/properties');
        if (propertiesResponse.ok) {
            const propertiesData = await propertiesResponse.json();
            if (propertiesData.code === 200 && propertiesData.data) {
                stats.value.totalProperties = propertiesData.data.length;
            }
        }

        // 模拟获取交易总数
        // 这里假设交易数是租赁合约数
        const leasesResponse = await fetch('http://localhost:8080/api/leases');
        if (leasesResponse.ok) {
            const leasesData = await leasesResponse.json();
            if (leasesData.code === 200 && leasesData.data) {
                stats.value.totalTransactions = leasesData.data.length;
            }
        }
    } catch (error) {
        console.error('获取统计数据失败:', error);
    }
};

// 获取最近活动
const fetchActivities = async () => {
    loading.value = true;
    try {
        // 获取用户数据
        const usersResponse = await fetch('http://localhost:8080/api/users');
        let users = [];
        if (usersResponse.ok) {
            const usersData = await usersResponse.json();
            if (usersData.code === 200 && usersData.data) {
                users = usersData.data;
            }
        }

        // 获取房源数据
        const propertiesResponse = await fetch('http://localhost:8080/api/properties');
        let properties = [];
        if (propertiesResponse.ok) {
            const propertiesData = await propertiesResponse.json();
            if (propertiesData.code === 200 && propertiesData.data) {
                properties = propertiesData.data;
            }
        }

        // 获取租赁合约数据
        const leasesResponse = await fetch('http://localhost:8080/api/leases');
        let leases = [];
        if (leasesResponse.ok) {
            const leasesData = await leasesResponse.json();
            if (leasesData.code === 200 && leasesData.data) {
                leases = leasesData.data;
            }
        }

        // 生成最近活动数据
        const generatedActivities = [];

        // 计算相对时间的函数
        const getRelativeTime = (dateString) => {
            if (!dateString) {
                return '未知时间';
            }
            
            const date = new Date(dateString);
            const now = new Date();
            const diffMs = now - date;
            const diffMinutes = Math.floor(diffMs / (1000 * 60));
            
            if (diffMinutes < 1) {
                return '刚刚';
            } else if (diffMinutes < 60) {
                return `${diffMinutes}分钟前`;
            } else if (diffMinutes < 1440) {
                const hours = Math.floor(diffMinutes / 60);
                return `${hours}小时前`;
            } else {
                const days = Math.floor(diffMinutes / 1440);
                return `${days}天前`;
            }
        };

        // 添加用户注册活动
        users.forEach((user, index) => {
            if (index < 2) {
                const roleText = user.role === 'landlord' ? '房东' : '租客';
                const time = getRelativeTime(user.created_at || user.createdAt);
                generatedActivities.push({
                    id: generatedActivities.length + 1,
                    type: 'user',
                    icon: '👤',
                    content: `新用户 ${user.username} 注册成为${roleText}`,
                    time: time,
                    timestamp: user.created_at || user.createdAt
                });
            }
        });

        // 添加房源发布活动
        properties.forEach((property, index) => {
            if (index < 2) {
                const landlord = users.find(u => u.id === property.landlord_id);
                const landlordName = landlord ? landlord.username : '未知房东';
                const time = getRelativeTime(property.created_at || property.createdAt);
                generatedActivities.push({
                    id: generatedActivities.length + 1,
                    type: 'property',
                    icon: '🏠',
                    content: `房东 ${landlordName} 发布了新房源`,
                    time: time,
                    timestamp: property.created_at || property.createdAt
                });
            }
        });

        // 添加租金支付活动
        leases.forEach((lease, index) => {
            if (index < 2) {
                const tenant = users.find(u => u.id === lease.tenant_id);
                const tenantName = tenant ? tenant.username : '未知租客';
                const time = getRelativeTime(lease.created_at || lease.createdAt || lease.start_date);
                generatedActivities.push({
                    id: generatedActivities.length + 1,
                    type: 'transaction',
                    icon: '💳',
                    content: `租客 ${tenantName} 支付了租金`,
                    time: time,
                    timestamp: lease.created_at || lease.createdAt || lease.start_date
                });
            }
        });

        // 按时间排序，最近的活动排在前面
        generatedActivities.sort((a, b) => {
            const dateA = new Date(a.timestamp || 0);
            const dateB = new Date(b.timestamp || 0);
            return dateB - dateA; // 降序排列，最新的在前面
        });

        // 只保留最近的4条活动
        activities.value = generatedActivities.slice(0, 4);
    } catch (error) {
        console.error('获取最近活动失败:', error);
        activities.value = [];
    } finally {
        loading.value = false;
    }
};

// 组件挂载时获取数据
onMounted(() => {
    fetchStats();
    fetchActivities();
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

.stat-card .icon.users {
    background: rgba(79, 172, 254, 0.1);
    color: #4facfe;
}

.stat-card .icon.properties {
    background: rgba(102, 191, 171, 0.1);
    color: #66bfab;
}

.stat-card .icon.transactions {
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

/* 数据图表区域 */
.charts-section {
    display: grid;
    grid-template-columns: 2fr 1fr;
    gap: 20px;
    margin-bottom: 30px;
}

.chart-card {
    background: #ffffff;
    padding: 25px;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.chart-card h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 20px;
    color: #333;
}

.chart-placeholder {
    height: 250px;
    background: #f5f7fa;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #999;
}

/* 最近活动 */
.activity-section {
    background: #ffffff;
    padding: 25px;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.activity-section h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 20px;
    color: #333;
}

.activity-list {
    list-style: none;
}

.activity-item {
    padding: 15px 0;
    border-bottom: 1px solid #e0e0e0;
    display: flex;
    align-items: flex-start;
    gap: 15px;
}

.activity-item:last-child {
    border-bottom: none;
}

.activity-icon {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
}

.activity-icon.user {
    background: rgba(79, 172, 254, 0.1);
    color: #4facfe;
}

.activity-icon.property {
    background: rgba(102, 191, 171, 0.1);
    color: #66bfab;
}

.activity-icon.transaction {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.activity-content {
    flex: 1;
}

.activity-content p {
    font-size: 14px;
    margin-bottom: 5px;
}

.activity-time {
    font-size: 12px;
    color: #999;
}

/* 加载状态 */
.loading {
    text-align: center;
    padding: 20px;
    color: #999;
}
</style>