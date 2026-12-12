<template>
    <div class="container">
        <!-- 搜索栏 -->
        <div class="banner">
            <div class="banner-content">
                <h1>寻找理想的租房</h1>
                <p>基于区块链技术，安全透明的房屋租赁平台</p>
                <form class="search-form">
                    <input type="text" v-model="searchKeyword" placeholder="输入地址、小区名称...">
                    <select v-model="selectedArea">
                        <option value="all">所有区域</option>
                        <option value="center">市中心</option>
                        <option value="suburb">郊区</option>
                        <option value="business">商圈</option>
                    </select>
                    <select v-model="selectedPrice">
                        <option value="all">所有价格</option>
                        <option value="1-1000">1-1000元</option>
                        <option value="1000-3000">1000-3000元</option>
                        <option value="3000-5000">3000-5000元</option>
                        <option value="5000+">5000元以上</option>
                    </select>
                    <button type="button" @click="handleSearch">搜索</button>
                </form>
            </div>
        </div>

        <!-- 推荐房源 -->
        <div class="section">
            <div class="section-header">
                <h2 class="section-title">房源列表</h2>
            </div>
            
            <!-- 加载状态 -->
            <div v-if="loading" class="loading-state">
                <div class="loading-spinner"></div>
                <p>加载中...</p>
            </div>
            
            <!-- 无房源状态 -->
            <div v-else-if="!properties || properties.length === 0" class="empty-state">
                <div class="empty-icon">🏠</div>
                <h3>暂无房源</h3>
                <p>当前没有可用的房源</p>
            </div>
            
            <!-- 房源列表 -->
            <div v-else class="property-grid">
                <div v-for="property in paginatedProperties" :key="property.id" class="property-card">
                    <div class="property-image">
                        <img 
                            v-if="property.images && parseImages(property.images).length > 0" 
                            :src="parseImages(property.images)[0]" 
                            :alt="property.title"
                        >
                        <span v-else>🏠</span>
                    </div>
                    <div class="property-info">
                        <div :class="['property-status', {
                            'status-published': property.status === 'published',
                            'status-rented': property.status === 'rented'
                        }]">
                            {{ property.status === 'published' ? '空置' : property.status === 'rented' ? '已出租' : property.status }}
                        </div>
                        <h3>{{ property.title }}</h3>
                        <div class="property-details">
                            <span>{{ property.house_type }}</span>
                            <span>{{ property.area_size }}㎡</span>
                            <span>{{ getDirectionText(property.direction) }}</span>
                        </div>
                        <div class="property-price">¥{{ property.rent.toLocaleString() }}/月</div>
                        <div class="property-tags">
                            <span v-if="property.air_conditioner" class="tag">空调</span>
                            <span v-if="property.refrigerator" class="tag">冰箱</span>
                            <span v-if="property.washer" class="tag">洗衣机</span>
                            <span v-if="property.tv" class="tag">电视</span>
                            <span v-if="property.wifi" class="tag">网络</span>
                        </div>
                        <div class="property-landlord">
                            房东: {{ property.landlordUsername || property.landlord_username || '未知' }}
                        </div>
                        <div class="property-actions">
                            <button class="btn btn-primary" @click="viewPropertyDetail(property)">查看详情</button>
                            <button v-if="property.status === 'published'" class="btn btn-success" @click="openRentalApplyModal(property)">租赁申请</button>
                        </div>
                    </div>
                </div>
            </div>

            <!-- 分页控件 -->
            <div v-if="!loading && filteredProperties.length > 0" class="pagination">
                <button class="page-btn" @click="currentPage > 1 && currentPage--" :disabled="currentPage === 1">上一页</button>
                <button 
                    v-for="page in totalPages" 
                    :key="page"
                    class="page-btn" 
                    :class="{ 'active': currentPage === page }"
                    @click="currentPage = page"
                >
                    {{ page }}
                </button>
                <button class="page-btn" @click="currentPage < totalPages && currentPage++" :disabled="currentPage === totalPages">下一页</button>
            </div>
        </div>



        <!-- 房源详情模态框 -->
        <div class="modal-overlay" v-if="showDetailModal" @click="closeDetailModal">
            <div class="modal-content modal-content-large" @click.stop>
                <div class="modal-header">
                    <h2>房源详情</h2>
                    <button class="close-btn" @click="closeDetailModal">&times;</button>
                </div>
                <div class="modal-body">
                    <div v-if="selectedProperty" class="property-detail">
                        <!-- 图片轮播 -->
                        <div class="property-images">
                            <div class="carousel-container">
                                <div v-if="parseImages(selectedProperty.images).length > 1" class="carousel-controls">
                                    <button class="carousel-btn prev" @click="prevImage">&lt;</button>
                                    <button class="carousel-btn next" @click="nextImage">&gt;</button>
                                </div>
                                <img 
                                    v-if="parseImages(selectedProperty.images).length > 0" 
                                    :src="parseImages(selectedProperty.images)[currentImageIndex]" 
                                    :alt="selectedProperty.title + ' 图片 ' + (currentImageIndex + 1)"
                                    class="carousel-image"
                                >
                                <div v-else class="no-images">
                                    <span>🏠</span>
                                    <p>暂无图片</p>
                                </div>
                                <div v-if="parseImages(selectedProperty.images).length > 1" class="carousel-indicators">
                                    <span 
                                        v-for="(image, index) in parseImages(selectedProperty.images)" 
                                        :key="index" 
                                        :class="{ active: index === currentImageIndex }"
                                        @click="currentImageIndex = index"
                                    ></span>
                                </div>
                            </div>
                        </div>

                        <!-- 基本信息 -->
                        <div class="property-detail-section">
                            <h3>基本信息</h3>
                            <div class="detail-grid">
                                <div class="detail-item">
                                    <label>房源标题</label>
                                    <span>{{ selectedProperty.title }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>所在区域</label>
                                    <span>{{ selectedProperty.area === 'center' ? '市中心' : selectedProperty.area === 'suburb' ? '郊区' : selectedProperty.area === 'business' ? '商圈' : selectedProperty.area }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>详细地址</label>
                                    <span>{{ selectedProperty.address }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>详细描述</label>
                                    <span>{{ selectedProperty.description }}</span>
                                </div>
                            </div>
                        </div>

                        <!-- 房屋属性 -->
                        <div class="property-detail-section">
                            <h3>房屋属性</h3>
                            <div class="detail-grid">
                                <div class="detail-item">
                                    <label>户型</label>
                                    <span>{{ selectedProperty.house_type }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>建筑面积</label>
                                    <span>{{ selectedProperty.area_size }}㎡</span>
                                </div>
                                <div class="detail-item">
                                    <label>朝向</label>
                                    <span>{{ getDirectionText(selectedProperty.direction) }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>装修情况</label>
                                    <span>{{ getDecorationText(selectedProperty.decoration) }}</span>
                                </div>
                            </div>
                        </div>

                        <!-- 租赁信息 -->
                        <div class="property-detail-section">
                            <h3>租赁信息</h3>
                            <div class="detail-grid">
                                <div class="detail-item">
                                    <label>租金</label>
                                    <span>¥{{ selectedProperty.rent.toLocaleString() }}/月</span>
                                </div>
                                <div class="detail-item">
                                    <label>押金</label>
                                    <span>¥{{ selectedProperty.deposit.toLocaleString() }}</span>
                                </div>

                                <div class="detail-item">
                                    <label>房源状态</label>
                                    <span :class="{
                                        'status-badge-pending': selectedProperty.status === 'pending',
                                        'status-badge-published': selectedProperty.status === 'published',
                                        'status-badge-rented': selectedProperty.status === 'rented',
                                        'status-badge-rejected': selectedProperty.status === 'rejected'
                                    }">
                                        {{ selectedProperty.status === 'pending' ? '待审核' : selectedProperty.status === 'published' ? '已发布' : selectedProperty.status === 'rented' ? '已出租' : '未通过' }}
                                    </span>
                                </div>
                            </div>
                        </div>

                        <!-- 配套设施 -->
                        <div class="property-detail-section">
                            <h3>配套设施</h3>
                            <div class="facility-list">
                                <span v-if="selectedProperty.air_conditioner" class="facility-badge">空调</span>
                                <span v-if="selectedProperty.refrigerator" class="facility-badge">冰箱</span>
                                <span v-if="selectedProperty.washer" class="facility-badge">洗衣机</span>
                                <span v-if="selectedProperty.tv" class="facility-badge">电视</span>
                                <span v-if="selectedProperty.wifi" class="facility-badge">网络</span>
                                <span v-if="selectedProperty.parking" class="facility-badge">停车位</span>
                                <span v-if="selectedProperty.gas" class="facility-badge">天然气</span>
                                <span v-if="selectedProperty.water_heater" class="facility-badge">热水器</span>
                                <span v-if="!selectedProperty.air_conditioner && !selectedProperty.refrigerator && !selectedProperty.washer && !selectedProperty.tv && !selectedProperty.wifi && !selectedProperty.parking && !selectedProperty.gas && !selectedProperty.water_heater" class="no-facilities">
                                    暂无配套设施
                                </span>
                            </div>
                        </div>

                        <!-- 房东信息 -->
                        <div class="property-detail-section">
                            <h3>房东信息</h3>
                            <div class="detail-grid">
                                <div class="detail-item">
                                    <label>房东姓名</label>
                                    <span>{{ selectedProperty.landlordUsername || selectedProperty.landlord_username || '未知' }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>电话号码</label>
                                    <span>{{ selectedProperty.landlord_phone || '未知' }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>区块链地址</label>
                                    <span class="hash-value">{{ selectedProperty.blockchain_address }}</span>
                                </div>
                            </div>
                        </div>

                        <!-- 区块链信息 -->
                        <div class="property-detail-section">
                            <h3>区块链信息</h3>
                            <div class="detail-grid">
                                <div class="detail-item">
                                    <label>数据哈希</label>
                                    <span class="hash-value">{{ selectedProperty.data_hash }}</span>
                                </div>
                                <div class="detail-item">
                                    <label>交易哈希</label>
                                    <span class="hash-value">{{ selectedProperty.transaction_hash || '未上链' }}</span>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button v-if="selectedProperty && selectedProperty.status === 'published'" class="btn btn-success" @click="openRentalApplyModal(selectedProperty)">租赁申请</button>
                    <button class="btn btn-primary" @click="closeDetailModal">关闭</button>
                </div>
            </div>
        </div>

        <!-- 租赁申请模态框 -->
        <div class="modal-overlay" v-if="showRentalApplyModal" @click="closeRentalApplyModal">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>租赁申请</h2>
                    <button class="close-btn" @click="closeRentalApplyModal">&times;</button>
                </div>
                <div class="modal-body">
                    <div v-if="rentalApplyProperty" class="rental-apply-form">
                        <h3>{{ rentalApplyProperty.title }}</h3>
                        <div class="form-group">
                            <label>租赁期限</label>
                            <select v-model="rentalApplyForm.leaseTerm" class="form-control">
                                <option value="1">1个月</option>
                                <option value="3">3个月</option>
                                <option value="6">6个月</option>
                                <option value="12">1年</option>
                                <option value="24">2年</option>
                            </select>
                        </div>
                        <div class="form-group">
                            <label>入住时间</label>
                            <input type="date" v-model="rentalApplyForm.moveInDate" class="form-control">
                        </div>
                        <div class="form-group">
                            <label>特殊需求或备注</label>
                            <textarea v-model="rentalApplyForm.notes" class="form-control" rows="3" placeholder="请输入特殊需求或备注"></textarea>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="closeRentalApplyModal">取消</button>
                    <button class="btn btn-success" @click="submitRentalApply">提交申请</button>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
import { ref, onMounted, inject, computed } from 'vue';

// 从父组件注入Web3状态和用户信息
const web3 = inject('web3');
const web3Connected = inject('web3Connected');
const currentAccount = inject('currentAccount');
const accounts = inject('accounts');
const userId = inject('userId');

// 智能合约
const rentalApplicationContract = ref(null);
const propertyContract = ref(null);
const leaseContract = ref(null);

// 房源列表
const properties = ref([]);
// 加载状态
const loading = ref(false);
// 搜索关键词
const searchKeyword = ref('');
// 选中的区域
const selectedArea = ref('all');
// 选中的价格
const selectedPrice = ref('all');
// 分页相关
const currentPage = ref(1);
const pageSize = ref(6);

// 计算过滤后的房源列表
const filteredProperties = computed(() => {
    let filtered = properties.value;
    
    // 关键词搜索
    if (searchKeyword.value) {
        const keyword = searchKeyword.value.toLowerCase();
        filtered = filtered.filter(property => 
            property.title.toLowerCase().includes(keyword) ||
            property.address.toLowerCase().includes(keyword) ||
            property.house_type.toLowerCase().includes(keyword)
        );
    }
    
    // 区域过滤
    if (selectedArea.value !== 'all') {
        filtered = filtered.filter(property => property.area === selectedArea.value);
    }
    
    // 价格过滤
    if (selectedPrice.value !== 'all') {
        const priceRange = selectedPrice.value.split('-');
        if (priceRange.length === 2) {
            const minPrice = parseFloat(priceRange[0]);
            const maxPrice = priceRange[1] === '+' ? Infinity : parseFloat(priceRange[1]);
            filtered = filtered.filter(property => property.rent >= minPrice && property.rent <= maxPrice);
        }
    }
    
    return filtered;
});

// 计算分页后的房源列表
const paginatedProperties = computed(() => {
    const startIndex = (currentPage.value - 1) * pageSize.value;
    const endIndex = startIndex + pageSize.value;
    return filteredProperties.value.slice(startIndex, endIndex);
});

// 计算总页数
const totalPages = computed(() => {
    return Math.ceil(filteredProperties.value.length / pageSize.value);
});

// 房源详情模态框
const showDetailModal = ref(false);
const selectedProperty = ref(null);
// 当前图片索引
const currentImageIndex = ref(0);

// 租赁申请模态框
const showRentalApplyModal = ref(false);
const rentalApplyProperty = ref(null);
const rentalApplyForm = ref({
    leaseTerm: '12',
    moveInDate: '',
    notes: ''
});

// 获取房源列表
const fetchProperties = async () => {
    loading.value = true;
    try {
        const response = await fetch('http://localhost:8080/api/properties');
        if (!response.ok) {
            throw new Error('获取房源列表失败');
        }
        const data = await response.json();
        if (data.code === 200) {
            // 过滤出已通过审核的房源（状态为published或rented）
            properties.value = (data.data || []).filter(property => 
                property.status === 'published' || property.status === 'rented'
            );
            console.log('获取房源列表成功，共', properties.value.length, '条');
        } else {
            console.error('获取房源列表失败:', data.message);
        }
    } catch (error) {
        console.error('获取房源列表失败:', error);
    } finally {
        loading.value = false;
    }
};

// 处理搜索
const handleSearch = () => {
    // 搜索时重置页码为1
    currentPage.value = 1;
    console.log('搜索:', searchKeyword.value, selectedArea.value, selectedPrice.value);
};

// 解析图片数据
const parseImages = (imagesData) => {
    if (!imagesData) return [];
    try {
        // 尝试解析为JSON数组
        const images = JSON.parse(imagesData);
        return Array.isArray(images) ? images : [];
    } catch (error) {
        console.error('解析图片数据失败:', error);
        return [];
    }
};

// 方向映射
const getDirectionText = (direction) => {
    const directionMap = {
        'east': '东',
        'south': '南',
        'west': '西',
        'north': '北',
        'northeast': '东北',
        'southeast': '东南',
        'northwest': '西北',
        'southwest': '西南'
    };
    return directionMap[direction] || direction;
};

// 装修情况映射
const getDecorationText = (decoration) => {
    const decorationMap = {
        'rough': '毛坯',
        'simple': '简装',
        'medium': '中装',
        'luxury': '精装'
    };
    return decorationMap[decoration] || decoration;
};

// 租赁方式映射
const getRentTypeText = (rentType) => {
    const rentTypeMap = {
        'whole': '整租',
        'shared': '合租',
        'short': '短租'
    };
    return rentTypeMap[rentType] || rentType;
};

// 查看房源详情
const viewPropertyDetail = (property) => {
    selectedProperty.value = property;
    currentImageIndex.value = 0; // 重置图片索引
    showDetailModal.value = true;
};

// 关闭详情模态框
const closeDetailModal = () => {
    showDetailModal.value = false;
    selectedProperty.value = null;
    currentImageIndex.value = 0; // 重置图片索引
};

// 切换到上一张图片
const prevImage = () => {
    if (selectedProperty.value) {
        const images = parseImages(selectedProperty.value.images);
        if (images.length > 1) {
            currentImageIndex.value = (currentImageIndex.value - 1 + images.length) % images.length;
        }
    }
};

// 切换到下一张图片
const nextImage = () => {
    if (selectedProperty.value) {
        const images = parseImages(selectedProperty.value.images);
        if (images.length > 1) {
            currentImageIndex.value = (currentImageIndex.value + 1) % images.length;
        }
    }
};

// 打开租赁申请模态框
const openRentalApplyModal = (property) => {
    // 检查当前钱包地址是否与房源发布者的钱包地址相同
    if (web3.value && currentAccount.value && property.blockchain_address) {
        const currentAddress = currentAccount.value.toLowerCase();
        const landlordAddress = property.blockchain_address.toLowerCase();
        
        if (currentAddress === landlordAddress) {
            alert('不能使用发布房源的钱包发起租赁申请，请在导航栏切换其他钱包');
            return;
        }
    }
    
    rentalApplyProperty.value = property;
    // 设置默认入住日期为今天
    const today = new Date();
    const formattedDate = today.toISOString().split('T')[0];
    rentalApplyForm.value = {
        leaseTerm: '12',
        moveInDate: formattedDate,
        notes: ''
    };
    showRentalApplyModal.value = true;
};

// 关闭租赁申请模态框
const closeRentalApplyModal = () => {
    showRentalApplyModal.value = false;
    rentalApplyProperty.value = null;
    rentalApplyForm.value = {
        leaseTerm: '12',
        moveInDate: '',
        notes: ''
    };
};

// 提交租赁申请
const submitRentalApply = async () => {
    try {
        if (!rentalApplicationContract.value || !web3.value || !currentAccount.value) {
            alert('请先连接区块链钱包！');
            return;
        }
        
        // 验证入住日期不能早于当前日期
        const today = new Date();
        today.setHours(0, 0, 0, 0);
        const moveInDate = new Date(rentalApplyForm.value.moveInDate);
        moveInDate.setHours(0, 0, 0, 0);
        
        if (moveInDate < today) {
            alert('入住日期不能早于当前日期！');
            return;
        }
        
        // 准备申请数据
        const applicationData = {
            propertyId: rentalApplyProperty.value.id,
            tenantId: userId.value || 1, // 使用从登录状态获取的用户ID，默认为1
            leaseTerm: parseInt(rentalApplyForm.value.leaseTerm),
            moveInDate: rentalApplyForm.value.moveInDate,
            notes: rentalApplyForm.value.notes
        };
        
        // 生成数据哈希
        const dataHash = generateDataHash(applicationData);
        
        // 调用智能合约创建申请
        const result = await rentalApplicationContract.value.methods
            .createApplication(rentalApplyProperty.value.id, dataHash)
            .send({ 
                from: currentAccount.value,
                gas: 3000000 // 增加gas limit
            });
        
        console.log('智能合约调用成功:', result);
        
        // 更新链上房源状态为已出租
        if (propertyContract.value) {
            try {
                await propertyContract.value.methods
                    .updatePropertyStatus(rentalApplyProperty.value.id, 2) // 2 表示 Rented 状态
                    .send({ 
                        from: currentAccount.value,
                        gas: 3000000
                    });
            } catch (error) {
                // 继续执行，不中断流程
            }
        }
        
        // 提取交易哈希
        const transactionHash = result.transactionHash;
        
        // 准备存储到数据库的数据
        const dbData = {
            property_id: applicationData.propertyId,
            tenant_id: applicationData.tenantId,
            lease_term: applicationData.leaseTerm,
            move_in_date: applicationData.moveInDate,
            notes: applicationData.notes,
            data_hash: dataHash,
            transaction_hash: transactionHash,
            status: 'pending'
        };
        
        // 存储到数据库
        const response = await fetch('http://localhost:8080/api/rental-applications/add', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(dbData)
        });
        
        if (!response.ok) {
            throw new Error('存储到数据库失败');
        }
        
        const dbResult = await response.json();
        console.log('存储到数据库成功:', dbResult);
        
        // 显示成功提示
        alert('租赁申请提交成功！');
        closeRentalApplyModal();
        
        // 刷新房源列表，更新状态
        await fetchProperties();
    } catch (error) {
        console.error('提交租赁申请失败:', error);
        alert('提交租赁申请失败，请重试！');
    }
};



// 加载智能合约
const loadContracts = async () => {
    try {
        // 加载租赁申请合约
        const rentalAppResponse = await fetch('/contracts/RentalApplicationContract.json');
        const rentalAppContractData = await rentalAppResponse.json();
        
        rentalApplicationContract.value = new web3.value.eth.Contract(
            rentalAppContractData.abi,
            rentalAppContractData.networks['5777'].address
        );
        
        console.log('RentalApplicationContract loaded:', rentalApplicationContract.value);
        
        // 加载房源合约
        const propertyResponse = await fetch('/contracts/PropertyContract.json');
        const propertyContractData = await propertyResponse.json();
        
        propertyContract.value = new web3.value.eth.Contract(
            propertyContractData.abi,
            propertyContractData.networks['5777'].address
        );
        
        console.log('PropertyContract loaded:', propertyContract.value);
        
        // 加载租赁合约
        const leaseResponse = await fetch('/contracts/LeaseContract.json');
        const leaseContractData = await leaseResponse.json();
        
        leaseContract.value = new web3.value.eth.Contract(
            leaseContractData.abi,
            leaseContractData.networks['5777'].address
        );
        
        console.log('LeaseContract loaded:', leaseContract.value);
    } catch (error) {
        console.error('Failed to load contracts:', error);
    }
};

// 生成数据哈希
const generateDataHash = (data) => {
    // 这里使用简单的哈希生成方法，实际项目中应该使用更安全的哈希算法
    return web3.value.utils.sha3(JSON.stringify(data));
};

// 组件挂载时获取房源列表和加载合约
onMounted(async () => {
    await fetchProperties();
    if (web3 && web3.value) {
        await loadContracts();
    }
});
</script>

<style scoped>
.container {
    max-width: 1200px;
    margin: 0 auto;
    padding: 20px;
}

/* 横幅样式 */
.banner {
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    border-radius: 20px;
    padding: 60px 40px;
    margin-bottom: 40px;
    color: white;
    text-align: center;
    box-shadow: 0 10px 30px rgba(79, 172, 254, 0.3);
}

.banner h1 {
    font-size: 2.5rem;
    font-weight: 700;
    margin-bottom: 15px;
}

.banner p {
    font-size: 1.2rem;
    margin-bottom: 30px;
    opacity: 0.9;
}

.search-form {
    display: flex;
    background: white;
    border-radius: 10px;
    padding: 10px;
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.1);
    max-width: 800px;
    margin: 0 auto;
}

.search-form input {
    flex: 1;
    padding: 15px;
    border: none;
    outline: none;
    font-size: 14px;
}

.search-form select {
    padding: 15px;
    border: none;
    outline: none;
    font-size: 14px;
    border-left: 1px solid #e0e0e0;
}

.search-form button {
    padding: 0 30px;
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    border: none;
    border-radius: 6px;
    color: white;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.3s ease;
}

.search-form button:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 15px rgba(79, 172, 254, 0.3);
}

/* 推荐房源 */
.section {
    margin-bottom: 50px;
}

.section-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
}

.section-title {
    font-size: 1.5rem;
    font-weight: 700;
    color: #333;
}

.section-link {
    color: #4facfe;
    font-size: 14px;
    font-weight: 500;
    text-decoration: none;
}

.property-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 20px;
}

.property-card {
    background: #ffffff;
    border-radius: 15px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    overflow: hidden;
    transition: all 0.3s ease;
}

.property-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.15);
}

.property-image {
    width: 100%;
    height: 200px;
    background: #f5f7fa;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #999;
    font-size: 40px;
}

.property-info {
    padding: 20px;
    position: relative;
}

.property-info h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 10px;
    color: #333;
}

.property-details {
    display: flex;
    gap: 15px;
    margin-bottom: 15px;
    font-size: 14px;
    color: #666;
}

.property-price {
    font-size: 18px;
    font-weight: 600;
    color: #4facfe;
    margin-bottom: 15px;
}

.property-tags {
    display: flex;
    gap: 8px;
    margin-bottom: 15px;
}

.tag {
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    background: #f0f8ff;
    color: #3a86ff;
}

.tag.status-published {
    background: rgba(39, 174, 96, 0.1);
    color: #27ae60;
}

.tag.status-rented {
    background: rgba(33, 150, 243, 0.1);
    color: #2196f3;
}

.property-status {
    position: absolute;
    top: 20px;
    right: 20px;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 500;
}

.property-status.status-published {
    background: rgba(39, 174, 96, 0.1);
    color: #27ae60;
}

.property-status.status-rented {
    background: rgba(33, 150, 243, 0.1);
    color: #2196f3;
}

.property-landlord {
    font-size: 12px;
    color: #666;
    margin-bottom: 10px;
}

.property-actions {
    display: flex;
    gap: 10px;
}

.btn {
    padding: 10px 20px;
    border: none;
    border-radius: 6px;
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.3s ease;
    flex: 1;
}

.btn-primary {
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    color: white;
}

.btn-primary:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 15px rgba(79, 172, 254, 0.3);
}

.btn-success {
    background: linear-gradient(135deg, #4CAF50 0%, #45a049 100%);
    color: white;
}

.btn-success:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 15px rgba(76, 175, 80, 0.3);
}

.btn-secondary {
    background: #6c757d;
    color: white;
}

.btn-secondary:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 15px rgba(108, 117, 125, 0.3);
}

/* 表单样式 */
.form-group {
    margin-bottom: 20px;
}

.form-group label {
    display: block;
    margin-bottom: 8px;
    font-size: 14px;
    font-weight: 500;
    color: #333;
}

.form-control {
    width: 100%;
    padding: 10px;
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    font-size: 14px;
    transition: border-color 0.3s ease;
}

.form-control:focus {
    outline: none;
    border-color: #4facfe;
    box-shadow: 0 0 0 2px rgba(79, 172, 254, 0.1);
}

.rental-apply-form h3 {
    margin-bottom: 20px;
    color: #333;
    font-size: 16px;
    font-weight: 600;
}

/* 热门区域 */
.area-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 20px;
}

.area-card {
    background: #ffffff;
    border-radius: 15px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 30px;
    text-align: center;
    transition: all 0.3s ease;
    cursor: pointer;
}

.area-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.15);
}

.area-card .icon {
    font-size: 2.5rem;
    margin-bottom: 15px;
}

.area-card h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 5px;
}

.area-card p {
    font-size: 14px;
    color: #666;
}

/* 最新动态 */
.news-list {
    display: flex;
    flex-direction: column;
    gap: 20px;
}

.news-item {
    background: #ffffff;
    border-radius: 15px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 25px;
    transition: all 0.3s ease;
}

.news-item:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.15);
}

.news-item h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 10px;
    color: #333;
}

.news-item p {
    font-size: 14px;
    color: #666;
    margin-bottom: 10px;
}

.news-meta {
    font-size: 12px;
    color: #999;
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
    border-top: 3px solid #4facfe;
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

/* 图片样式 */
.property-image img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 0;
}

/* 模态框样式 */
.modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
}

.modal-content {
    background: white;
    border-radius: 10px;
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.2);
    width: 90%;
    max-width: 800px;
    max-height: 90vh;
    overflow-y: auto;
}

.modal-content-large {
    max-width: 900px;
}

.modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 20px;
    border-bottom: 1px solid #e0e0e0;
}

.modal-header h2 {
    margin: 0;
    font-size: 18px;
    font-weight: 600;
    color: #333;
}

.close-btn {
    background: none;
    border: none;
    font-size: 24px;
    cursor: pointer;
    color: #999;
    padding: 0;
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    transition: all 0.3s ease;
}

.close-btn:hover {
    background: #f5f5f5;
    color: #333;
}

.modal-body {
    padding: 20px;
}

.modal-footer {
    display: flex;
    justify-content: flex-end;
    padding: 20px;
    border-top: 1px solid #e0e0e0;
    gap: 10px;
}

/* 房源详情样式 */
.property-detail {
    display: flex;
    flex-direction: column;
    gap: 25px;
}

.property-images {
    width: 100%;
    height: 400px;
    position: relative;
    border-radius: 10px;
    overflow: hidden;
    background: #f5f7fa;
}

.carousel-container {
    width: 100%;
    height: 100%;
    position: relative;
}

.carousel-controls {
    position: absolute;
    top: 50%;
    left: 0;
    right: 0;
    transform: translateY(-50%);
    display: flex;
    justify-content: space-between;
    padding: 0 20px;
    z-index: 10;
}

.carousel-btn {
    background: rgba(0, 0, 0, 0.5);
    color: white;
    border: none;
    border-radius: 50%;
    width: 40px;
    height: 40px;
    font-size: 20px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.3s ease;
}

.carousel-btn:hover {
    background: rgba(0, 0, 0, 0.7);
    transform: scale(1.1);
}

.carousel-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: all 0.3s ease;
}

.carousel-indicators {
    position: absolute;
    bottom: 20px;
    left: 0;
    right: 0;
    display: flex;
    justify-content: center;
    gap: 10px;
    z-index: 10;
}

.carousel-indicators span {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.5);
    cursor: pointer;
    transition: all 0.3s ease;
}

.carousel-indicators span.active {
    background: white;
    transform: scale(1.2);
}

.no-images {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    color: #999;
}

.no-images span {
    font-size: 80px;
    margin-bottom: 20px;
}

.property-detail-section {
    border: 1px solid #e0e0e0;
    border-radius: 10px;
    padding: 20px;
    background: #fafafa;
}

.property-detail-section h3 {
    margin: 0 0 15px 0;
    font-size: 16px;
    font-weight: 600;
    color: #333;
}

.detail-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 15px;
}

.detail-item {
    display: flex;
    flex-direction: column;
    gap: 5px;
}

.detail-item label {
    font-size: 14px;
    color: #666;
    font-weight: 500;
}

.detail-item span {
    font-size: 14px;
    color: #333;
    word-break: break-word;
}

/* 状态徽章 */
.status-badge-pending {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.status-badge-published {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    background: rgba(76, 175, 80, 0.1);
    color: #4caf50;
}

.status-badge-rented {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    background: rgba(33, 150, 243, 0.1);
    color: #2196f3;
}

.status-badge-rejected {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    background: rgba(231, 76, 60, 0.1);
    color: #e74c3c;
}

/* 设施列表 */
.facility-list {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
}

.facility-badge {
    padding: 6px 14px;
    border-radius: 20px;
    font-size: 13px;
    background: #f0f8ff;
    color: #4facfe;
}

.no-facilities {
    color: #999;
    font-size: 14px;
}

/* 哈希值 */
.hash-value {
    font-family: 'Courier New', Courier, monospace;
    font-size: 12px;
    color: #666;
    word-break: break-all;
}

/* 分页控件 */
.pagination {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 10px;
    margin-top: 30px;
    padding-top: 20px;
    border-top: 1px solid #e0e0e0;
}

.page-btn {
    padding: 10px 16px;
    border: 1px solid #e0e0e0;
    background: white;
    border-radius: 6px;
    font-size: 14px;
    font-weight: 500;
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
</style>