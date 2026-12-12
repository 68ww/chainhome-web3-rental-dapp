<template>
    <div>
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>房源管理</h1>
        </div>

        <!-- 房源管理内容 -->
        <div class="property-management">
            <div class="search-box">
                <input type="text" v-model="searchKeyword" placeholder="搜索房源..." class="search-input">
                <button class="btn btn-primary" @click="handleSearch">
                    <i class="fas fa-search"></i> 搜索
                </button>
                <button class="btn btn-secondary" @click="showAddPropertyModal = true">添加房源</button>
            </div>
            
            <!-- 状态分类标签 -->
            <div class="status-tabs">
                <div 
                    v-for="status in statusOptions" 
                    :key="status.value"
                    :class="['status-tab', { active: selectedStatus === status.value }]"
                    @click="filterByStatus(status.value)"
                >
                    {{ status.label }}
                </div>
            </div>

            <!-- 加载状态 -->
            <div v-if="loadingProperties" class="loading-state">
                <div class="loading-spinner"></div>
                <p>加载中...</p>
            </div>
            
            <!-- 无房源状态 -->
            <div v-else-if="!properties || properties.length === 0" class="empty-state">
                <div class="empty-icon">🏠</div>
                <h3>暂无房源</h3>
                <p>点击"添加房源"按钮开始发布您的房源</p>
            </div>
            
            <!-- 房源列表 -->
            <div v-else-if="filteredProperties.length > 0" class="property-grid">
                <div v-for="property in getCurrentPageItems()" :key="property.id" class="property-card">
                    <div class="property-image">
                        <img 
                            v-if="property.images && parseImages(property.images).length > 0" 
                            :src="parseImages(property.images)[0]" 
                            :alt="property.title"
                        >
                        <span v-else>🏠</span>
                    </div>
                    <div class="property-info">
                        <h3>{{ property.title }}</h3>
                        <div class="property-details">
                            <span>{{ property.house_type }}</span>
                            <span>{{ property.area_size }}㎡</span>
                            <span>{{ getDirectionText(property.direction) }}</span>
                            <span>{{ getDecorationText(property.decoration) }}</span>

                        </div>
                        <div class="property-price">¥{{ property.rent.toLocaleString() }}/月</div>
                        <div class="property-tags">
                            <span v-if="property.air_conditioner" class="tag">空调</span>
                            <span v-if="property.refrigerator" class="tag">冰箱</span>
                            <span v-if="property.washer" class="tag">洗衣机</span>
                            <span v-if="property.tv" class="tag">电视</span>
                            <span v-if="property.wifi" class="tag">网络</span>
                        </div>
                        <div :class="['property-status', {
                            'status-rented': property.status === 'rented',
                            'status-vacant': property.status === 'published',
                            'status-pending': property.status === 'pending',
                            'status-rejected': property.status === 'rejected'
                        }]">
                            {{ property.status === 'rented' ? '已出租' : property.status === 'published' ? '空置' : property.status === 'pending' ? '待审核' : '未通过' }}
                        </div>
                        <div class="property-actions">
                            <button class="btn btn-sm btn-primary" @click="editProperty(property)">编辑</button>
                            <button class="btn btn-sm btn-secondary" @click="viewPropertyDetail(property)">查看详情</button>
                            <button v-if="property.status !== 'rented'" class="btn btn-sm btn-danger" @click="confirmDeleteProperty(property)">删除</button>
                        </div>
                    </div>
                </div>
            </div>

            <!-- 分页控件 -->
            <div v-if="filteredProperties.length > 0" class="pagination">
                <button class="btn btn-sm" @click="changePage(1)" :disabled="currentPage === 1">首页</button>
                <button class="btn btn-sm" @click="changePage(currentPage - 1)" :disabled="currentPage === 1">上一页</button>
                <span class="page-info">
                    第 {{ currentPage }} / {{ totalPages }} 页
                </span>
                <button class="btn btn-sm" @click="changePage(currentPage + 1)" :disabled="currentPage === totalPages">下一页</button>
                <button class="btn btn-sm" @click="changePage(totalPages)" :disabled="currentPage === totalPages">末页</button>
            </div>
        </div>

        <!-- 添加房源模态框 -->
        <div class="modal-overlay" v-if="showAddPropertyModal" @click="closeAddPropertyModal">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>添加房源</h2>
                    <button class="close-btn" @click="closeAddPropertyModal">&times;</button>
                </div>
                <div class="modal-body">
                    <form class="add-property-form">
                        <!-- 错误信息 -->
                        <div v-if="errorMessage" class="error-message">
                            {{ errorMessage }}
                        </div>
                        
                        <!-- 成功信息 -->
                        <div v-if="successMessage" class="success-message">
                            {{ successMessage }}
                        </div>
                        
                        <!-- 基本信息 -->
                        <div class="form-section">
                            <h3>基本信息</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="property-title">房源标题</label>
                                    <input type="text" id="property-title" v-model="formData.title" placeholder="请输入房源标题">
                                </div>
                                <div class="form-group">
                                    <label for="property-area">所在区域</label>
                                    <select id="property-area" v-model="formData.area">
                                        <option value="">请选择区域</option>
                                        <option value="center">市中心</option>
                                        <option value="suburb">郊区</option>
                                        <option value="business">商圈</option>
                                    </select>
                                </div>
                            </div>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="property-address">详细地址</label>
                                    <input type="text" id="property-address" v-model="formData.address" placeholder="请输入详细地址">
                                </div>
                            </div>
                            <div class="form-group">
                                <label for="property-description">详细描述</label>
                                <textarea id="property-description" rows="4" v-model="formData.description" placeholder="请输入房源详细描述"></textarea>
                            </div>
                        </div>

                        <!-- 房屋属性 -->
                        <div class="form-section">
                            <h3>房屋属性</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="property-type">户型</label>
                                    <select id="property-type" v-model="formData.houseType">
                                        <option value="">请选择户型</option>
                                        <option value="1室0厅">1室0厅</option>
                                        <option value="1室1厅">1室1厅</option>
                                        <option value="2室1厅">2室1厅</option>
                                        <option value="2室2厅">2室2厅</option>
                                        <option value="3室2厅">3室2厅</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label for="property-area-size">建筑面积(㎡)</label>
                                    <input type="number" id="property-area-size" v-model="formData.areaSize" placeholder="请输入建筑面积">
                                </div>
                            </div>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="property-direction">朝向</label>
                                    <select id="property-direction" v-model="formData.direction">
                                        <option value="">请选择朝向</option>
                                        <option value="north">朝北</option>
                                        <option value="south">朝南</option>
                                        <option value="east">朝东</option>
                                        <option value="west">朝西</option>
                                        <option value="northeast">东北</option>
                                        <option value="northwest">西北</option>
                                        <option value="southeast">东南</option>
                                        <option value="southwest">西南</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label for="property-decoration">装修情况</label>
                                    <select id="property-decoration" v-model="formData.decoration">
                                        <option value="">请选择装修情况</option>
                                        <option value="rough">毛坯</option>
                                        <option value="simple">简装</option>
                                        <option value="medium">中装</option>
                                        <option value="luxury">精装</option>
                                    </select>
                                </div>
                            </div>
                        </div>

                        <!-- 租赁信息 -->
                        <div class="form-section">
                            <h3>租赁信息</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="property-rent">租金(元/月)</label>
                                    <input type="number" id="property-rent" v-model="formData.rent" @input="updateDeposit" placeholder="请输入租金">
                                </div>
                                <div class="form-group">
                                    <label for="property-deposit">押金(元)</label>
                                    <input type="number" id="property-deposit" v-model="formData.deposit" readonly placeholder="自动计算">
                                </div>
                            </div>
                        </div>

                        <!-- 配套设施 -->
                        <div class="form-section">
                            <h3>配套设施</h3>
                            <div class="facility-grid">
                                <div class="facility-item">
                                    <input type="checkbox" id="facility-aircon" v-model="formData.airConditioner">
                                    <label for="facility-aircon">空调</label>
                                </div>
                                <div class="facility-item">
                                    <input type="checkbox" id="facility-refrigerator" v-model="formData.refrigerator">
                                    <label for="facility-refrigerator">冰箱</label>
                                </div>
                                <div class="facility-item">
                                    <input type="checkbox" id="facility-washer" v-model="formData.washer">
                                    <label for="facility-washer">洗衣机</label>
                                </div>
                                <div class="facility-item">
                                    <input type="checkbox" id="facility-tv" v-model="formData.tv">
                                    <label for="facility-tv">电视</label>
                                </div>
                                <div class="facility-item">
                                    <input type="checkbox" id="facility-wifi" v-model="formData.wifi">
                                    <label for="facility-wifi">网络</label>
                                </div>
                                <div class="facility-item">
                                    <input type="checkbox" id="facility-parking" v-model="formData.parking">
                                    <label for="facility-parking">停车位</label>
                                </div>
                                <div class="facility-item">
                                    <input type="checkbox" id="facility-gas" v-model="formData.gas">
                                    <label for="facility-gas">天然气</label>
                                </div>
                                <div class="facility-item">
                                    <input type="checkbox" id="facility-water-heater" v-model="formData.waterHeater">
                                    <label for="facility-water-heater">热水器</label>
                                </div>
                            </div>
                        </div>

                        <!-- 图片上传 -->
                        <div class="form-section">
                            <h3>图片上传</h3>
                            <div class="image-upload">
                                <div class="upload-area">
                                    <input type="file" id="property-images" multiple accept="image/*" @change="handleImageUpload">
                                    <label for="property-images">
                                        <span class="upload-icon">📷</span>
                                        <p>点击或拖拽上传图片</p>
                                        <p class="upload-hint">支持JPG、PNG格式，最多上传3张</p>
                                    </label>
                                </div>
                                <!-- 图片预览 -->
                                <div v-if="previewImages.length > 0" class="image-preview">
                                    <h4>图片预览</h4>
                                    <div class="preview-grid">
                                        <div v-for="(image, index) in previewImages" :key="index" class="preview-item">
                                            <img :src="image" :alt="'预览图 ' + (index + 1)" class="preview-image">
                                            <button class="remove-image" @click="removeImage(index)">×</button>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </form>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="closeAddPropertyModal" :disabled="isLoading">取消</button>
                    <button class="btn btn-primary" @click="submitAddProperty" :disabled="isLoading">
                        <span v-if="isLoading">提交中...</span>
                        <span v-else>提交</span>
                    </button>
                </div>
            </div>
        </div>

        <!-- 房源详情模态框 -->
        <div class="modal-overlay" v-if="showDetailModal" @click="closeDetailModal">
            <div class="modal-content modal-content-large" @click.stop>
                <div class="modal-header">
                    <h2>房源详情</h2>
                    <button class="close-btn" @click="closeDetailModal">&times;</button>
                </div>
                <div class="modal-body" v-if="selectedProperty">
                    <!-- 图片轮播 -->
                    <div class="property-detail-images">
                        <div class="image-carousel">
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
                                <div v-else class="no-image">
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
                                    'status-badge-rented': selectedProperty.status === 'rented'
                                }">
                                    {{ selectedProperty.status === 'pending' ? '待审核' : selectedProperty.status === 'published' ? '空置' : selectedProperty.status === 'rented' ? '已出租' : '未通过' }}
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
                            <div class="detail-item">
                                <label>区块链地址</label>
                                <span class="hash-value">{{ selectedProperty.blockchain_address }}</span>
                            </div>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-primary" @click="closeDetailModal">关闭</button>
                </div>
            </div>
        </div>

        <!-- 编辑房源模态框 -->
        <div class="modal-overlay" v-if="showEditModal" @click="closeEditModal">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>编辑房源</h2>
                    <button class="close-btn" @click="closeEditModal">&times;</button>
                </div>
                <div class="modal-body">
                    <form class="add-property-form">
                        <!-- 错误信息 -->
                        <div v-if="editErrorMessage" class="error-message">
                            {{ editErrorMessage }}
                        </div>
                        
                        <!-- 成功信息 -->
                        <div v-if="editSuccessMessage" class="success-message">
                            {{ editSuccessMessage }}
                        </div>
                        
                        <!-- 基本信息 -->
                        <div class="form-section">
                            <h3>基本信息</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-title">房源标题</label>
                                    <input type="text" id="edit-property-title" v-model="editFormData.title" placeholder="请输入房源标题">
                                </div>
                                <div class="form-group">
                                    <label for="edit-property-area">所在区域</label>
                                    <select id="edit-property-area" v-model="editFormData.area">
                                        <option value="">请选择区域</option>
                                        <option value="center">市中心</option>
                                        <option value="suburb">郊区</option>
                                        <option value="business">商圈</option>
                                    </select>
                                </div>
                            </div>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-address">详细地址</label>
                                    <input type="text" id="edit-property-address" v-model="editFormData.address" placeholder="请输入详细地址">
                                </div>
                            </div>
                            <div class="form-group">
                                <label for="edit-property-description">详细描述</label>
                                <textarea id="edit-property-description" rows="4" v-model="editFormData.description" placeholder="请输入房源详细描述"></textarea>
                            </div>
                        </div>

                        <!-- 房屋属性 -->
                        <div class="form-section">
                            <h3>房屋属性</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-type">户型</label>
                                    <select id="edit-property-type" v-model="editFormData.houseType">
                                        <option value="">请选择户型</option>
                                        <option value="1室0厅">1室0厅</option>
                                        <option value="1室1厅">1室1厅</option>
                                        <option value="2室1厅">2室1厅</option>
                                        <option value="2室2厅">2室2厅</option>
                                        <option value="3室2厅">3室2厅</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label for="edit-property-area-size">建筑面积</label>
                                    <input type="number" id="edit-property-area-size" v-model="editFormData.areaSize" placeholder="请输入建筑面积">
                                </div>
                            </div>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-direction">朝向</label>
                                    <select id="edit-property-direction" v-model="editFormData.direction">
                                        <option value="">请选择朝向</option>
                                        <option value="east">东</option>
                                        <option value="south">南</option>
                                        <option value="west">西</option>
                                        <option value="north">北</option>
                                        <option value="northeast">东北</option>
                                        <option value="southeast">东南</option>
                                        <option value="northwest">西北</option>
                                        <option value="southwest">西南</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label for="edit-property-decoration">装修情况</label>
                                    <select id="edit-property-decoration" v-model="editFormData.decoration">
                                        <option value="">请选择装修情况</option>
                                        <option value="rough">毛坯</option>
                                        <option value="simple">简装</option>
                                        <option value="medium">中装</option>
                                        <option value="luxury">精装</option>
                                    </select>
                                </div>
                            </div>
                        </div>

                        <!-- 租赁信息 -->
                        <div class="form-section">
                            <h3>租赁信息</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-rent">租金</label>
                                    <input type="number" id="edit-property-rent" v-model="editFormData.rent" placeholder="请输入租金">
                                </div>
                                <div class="form-group">
                                    <label for="edit-property-deposit">押金</label>
                                    <input type="number" id="edit-property-deposit" v-model="editFormData.deposit" placeholder="请输入押金">
                                </div>
                            </div>
                        </div>

                        <!-- 配套设施 -->
                        <div class="form-section">
                            <h3>配套设施</h3>
                            <div class="facility-checkboxes">
                                <label>
                                    <input type="checkbox" v-model="editFormData.airConditioner"> 空调
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.refrigerator"> 冰箱
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.washer"> 洗衣机
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.tv"> 电视
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.wifi"> 网络
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.parking"> 停车位
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.gas"> 天然气
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.waterHeater"> 热水器
                                </label>
                            </div>
                        </div>

                        <!-- 图片上传 -->
                        <div class="form-section">
                            <h3>图片上传</h3>
                            <div class="image-upload">
                                <div class="upload-area">
                                    <input type="file" id="edit-property-images" multiple accept="image/*" @change="handleEditImageUpload">
                                    <label for="edit-property-images">
                                        <span class="upload-icon">📷</span>
                                        <p>点击或拖拽上传图片</p>
                                        <p class="upload-hint">支持JPG、PNG格式，最多上传3张</p>
                                    </label>
                                </div>
                                <!-- 图片预览 -->
                                <div v-if="editPreviewImages.length > 0" class="image-preview">
                                    <h4>图片预览</h4>
                                    <div class="preview-grid">
                                        <div v-for="(image, index) in editPreviewImages" :key="index" class="preview-item">
                                            <img :src="image" :alt="'预览图 ' + (index + 1)" class="preview-image">
                                            <button class="remove-image" @click="removeEditImage(index)">×</button>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </form>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="closeEditModal">取消</button>
                    <button class="btn btn-primary" @click="submitEditProperty" :disabled="isEditLoading">
                        {{ isEditLoading ? '提交中...' : '提交' }}
                    </button>
                </div>
            </div>
        </div>

        <!-- 删除确认模态框 -->
        <div class="modal-overlay" v-if="showDeleteModal" @click="closeDeleteModal">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>确认删除</h2>
                    <button class="close-btn" @click="closeDeleteModal">&times;</button>
                </div>
                <div class="modal-body">
                    <p>确定要删除房源 "{{ propertyToDelete?.title }}" 吗？此操作不可撤销。</p>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="closeDeleteModal">取消</button>
                    <button class="btn btn-danger" @click="deleteProperty" :disabled="isDeleteLoading">
                        {{ isDeleteLoading ? '删除中...' : '删除' }}
                    </button>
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

/* 房源管理 */
.property-management {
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

/* 状态分类标签 */
.status-tabs {
    display: flex;
    gap: 10px;
    margin-bottom: 20px;
    flex-wrap: wrap;
}

.status-tab {
    padding: 8px 16px;
    border: 1px solid #e0e0e0;
    border-radius: 20px;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.3s ease;
    background: #f5f7fa;
    color: #333;
}

.status-tab:hover {
    background: #e3f2fd;
    border-color: #3a86ff;
}

.status-tab.active {
    background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
    color: white;
    border-color: #3a86ff;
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

/* 房源网格 */
.property-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 20px;
    margin-bottom: 20px;
}

.property-card {
    background: #ffffff;
    border: 1px solid #e0e0e0;
    border-radius: 10px;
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
    color: #3a86ff;
    margin-bottom: 15px;
}

.property-tags {
    display: flex;
    gap: 8px;
    margin-bottom: 15px;
    flex-wrap: wrap;
}

.tag {
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    background: #f0f8ff;
    color: #3a86ff;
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

.status-rented {
    background: rgba(39, 174, 96, 0.1);
    color: #27ae60;
}

.status-vacant {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.status-pending {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.status-rejected {
    background: rgba(231, 76, 60, 0.1);
    color: #e74c3c;
}

.property-actions {
    display: flex;
    gap: 10px;
    margin-top: 15px;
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
    max-width: 800px;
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
.add-property-form {
    display: flex;
    flex-direction: column;
    gap: 20px;
}

.form-section {
    margin-bottom: 20px;
}

.form-section h3 {
    font-size: 16px;
    font-weight: 600;
    color: #333;
    margin-bottom: 15px;
}

.form-row {
    display: flex;
    gap: 15px;
    margin-bottom: 15px;
    flex-wrap: wrap;
}

.form-group {
    flex: 1;
    min-width: 200px;
}

.form-group label {
    display: block;
    font-size: 14px;
    font-weight: 500;
    color: #666;
    margin-bottom: 8px;
}

.form-group input,
.form-group select,
.form-group textarea {
    width: 100%;
    padding: 10px;
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    font-size: 14px;
    transition: border-color 0.3s ease;
}

.form-group input:focus,
.form-group select:focus,
.form-group textarea:focus {
    outline: none;
    border-color: #3a86ff;
}

.form-group textarea {
    resize: vertical;
    min-height: 100px;
}

/* 配套设施 */
.facility-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    gap: 15px;
}

.facility-item {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
    color: #666;
}

.facility-item input[type="checkbox"] {
    width: auto;
}

/* 图片上传 */
.image-upload {
    margin-top: 10px;
}

.upload-area {
    border: 2px dashed #e0e0e0;
    border-radius: 8px;
    padding: 40px 20px;
    text-align: center;
    cursor: pointer;
    transition: all 0.3s ease;
}

.upload-area:hover {
    border-color: #3a86ff;
    background: #f0f8ff;
}

.upload-area input[type="file"] {
    display: none;
}

.upload-icon {
    font-size: 40px;
    display: block;
    margin-bottom: 10px;
}

.upload-area p {
    margin: 5px 0;
    color: #666;
    font-size: 14px;
}

.upload-hint {
    font-size: 12px;
    color: #999;
}

/* 响应式设计 */
@media (max-width: 768px) {
    .modal-content {
        width: 95%;
    }
    
    .form-row {
        flex-direction: column;
    }
    
    .form-group {
        min-width: 100%;
    }
    
    .facility-grid {
        grid-template-columns: repeat(2, 1fr);
    }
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

/* 禁用状态 */
.btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
}

/* 图片预览 */
.image-preview {
    margin-top: 20px;
}

.image-preview h4 {
    font-size: 14px;
    font-weight: 600;
    color: #333;
    margin-bottom: 10px;
}

.preview-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
    gap: 10px;
}

.preview-item {
    position: relative;
    width: 100px;
    height: 100px;
    border-radius: 6px;
    overflow: hidden;
    border: 1px solid #e0e0e0;
}

.preview-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
}

.remove-image {
    position: absolute;
    top: 5px;
    right: 5px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background-color: rgba(255, 0, 0, 0.7);
    color: white;
    border: none;
    font-size: 14px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.3s ease;
}

.remove-image:hover {
    background-color: rgba(255, 0, 0, 1);
    transform: scale(1.1);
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

/* 房源图片样式 */
.property-image img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 6px;
}

/* 详情模态框样式 */
.modal-content-large {
    width: 80%;
    max-width: 900px;
    max-height: 90vh;
    overflow-y: auto;
}

/* 图片轮播 */
.property-detail-images {
    margin-bottom: 30px;
}

.image-carousel {
    position: relative;
    border-radius: 8px;
    overflow: hidden;
    background-color: #f5f5f5;
}

.carousel-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 300px;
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
    max-height: 400px;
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

.no-image {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 0;
    color: #999;
}

.no-image span {
    font-size: 60px;
    margin-bottom: 20px;
}

.no-image p {
    font-size: 16px;
}

/* 详情部分 */
.property-detail-section {
    margin-bottom: 30px;
    padding-bottom: 20px;
    border-bottom: 1px solid #e0e0e0;
}

.property-detail-section:last-child {
    border-bottom: none;
}

.property-detail-section h3 {
    font-size: 18px;
    font-weight: 600;
    color: #333;
    margin-bottom: 15px;
}

.detail-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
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

/* 分页控件 */
.pagination {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    margin-top: 30px;
    padding-top: 20px;
    border-top: 1px solid #e0e0e0;
}

.pagination .btn {
    padding: 6px 12px;
    font-size: 14px;
}

.pagination .btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
}

.pagination .page-info {
    font-size: 14px;
    color: #666;
    margin: 0 10px;
}

/* 状态标签 */
.status-badge-pending {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 12px;
    background-color: #fef3c7;
    color: #d97706;
    font-size: 12px;
    font-weight: 500;
}

.status-badge-published {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 12px;
    background-color: #d1fae5;
    color: #059669;
    font-size: 12px;
    font-weight: 500;
}

.status-badge-rented {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 12px;
    background-color: #fee2e2;
    color: #dc2626;
    font-size: 12px;
    font-weight: 500;
}

.status-badge-offline {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 12px;
    background-color: #e5e7eb;
    color: #6b7280;
    font-size: 12px;
    font-weight: 500;
}

.status-badge-rejected {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 12px;
    background-color: #fee2e2;
    color: #dc2626;
    font-size: 12px;
    font-weight: 500;
}

/* 配套设施列表 */
.facility-list {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
}

.facility-badge {
    display: inline-block;
    padding: 6px 12px;
    border-radius: 16px;
    background-color: #f3f4f6;
    color: #374151;
    font-size: 12px;
    font-weight: 500;
}

.no-facilities {
    font-size: 14px;
    color: #999;
    font-style: italic;
}

/* 哈希值样式 */
.hash-value {
    font-family: monospace;
    font-size: 12px;
    color: #666;
    word-break: break-all;
}
</style>

<script setup>
import { ref, inject, onMounted } from 'vue';

// 注入Web3状态
const web3 = inject('web3');
const web3Connected = inject('web3Connected');
const currentAccount = inject('currentAccount');

// 模态框状态
const showAddPropertyModal = ref(false);
// 加载状态
const isLoading = ref(false);
// 错误信息
const errorMessage = ref('');
// 成功信息
const successMessage = ref('');
// 房源列表
const properties = ref([]);
// 过滤后的房源列表
const filteredProperties = ref([]);
// 加载房源列表的状态
const loadingProperties = ref(false);
// 详情模态框状态
const showDetailModal = ref(false);
// 当前选中的房源
const selectedProperty = ref(null);
// 当前图片索引
const currentImageIndex = ref(0);

// 编辑模态框状态
const showEditModal = ref(false);
// 当前编辑的房源
const editingProperty = ref(null);
// 编辑表单数据
const editFormData = ref({
    title: '',
    area: '',
    address: '',
    description: '',
    houseType: '',
    areaSize: '',
    direction: '',
    decoration: '',
    rent: '',
    deposit: '',
    airConditioner: false,
    refrigerator: false,
    washer: false,
    tv: false,
    wifi: false,
    parking: false,
    gas: false,
    waterHeater: false,
    images: []
});
// 编辑图片预览列表
const editPreviewImages = ref([]);
// 编辑加载状态
const isEditLoading = ref(false);
// 编辑错误信息
const editErrorMessage = ref('');
// 编辑成功信息
const editSuccessMessage = ref('');

// 删除确认模态框状态
const showDeleteModal = ref(false);
// 要删除的房源
const propertyToDelete = ref(null);
// 删除加载状态
const isDeleteLoading = ref(false);

// 搜索关键词
const searchKeyword = ref('');
// 选中的状态
const selectedStatus = ref('all');
// 状态选项
const statusOptions = [
    { value: 'all', label: '全部' },
    { value: 'pending', label: '待审核' },
    { value: 'published', label: '空置' },
    { value: 'rented', label: '已出租' },
    { value: 'rejected', label: '未通过' }
];

// 分页相关
const currentPage = ref(1);
const itemsPerPage = ref(6);
const totalPages = ref(1);

// 表单数据
const formData = ref({
    title: '',
    area: '',
    address: '',
    description: '',
    houseType: '',
    areaSize: '',
    direction: '',
    decoration: '',
    rent: '',
    deposit: '',
    airConditioner: false,
    refrigerator: false,
    washer: false,
    tv: false,
    wifi: false,
    parking: false,
    gas: false,
    waterHeater: false,
    images: []
});

// 图片预览列表
const previewImages = ref([]);

// 合约实例
let propertyContract = null;
let contractAddress = '';

// 关闭模态框
const closeAddPropertyModal = () => {
    showAddPropertyModal.value = false;
    // 重置表单
    resetForm();
};

// 重置表单
const resetForm = () => {
    formData.value = {
        title: '',
        area: '',
        address: '',
        description: '',
        houseType: '',
        areaSize: '',
        direction: '',
        decoration: '',
        rent: '',
        deposit: '',
        rentType: '',
        airConditioner: false,
        refrigerator: false,
        washer: false,
        tv: false,
        wifi: false,
        parking: false,
        gas: false,
        waterHeater: false,
        images: []
    };
    previewImages.value = [];
    errorMessage.value = '';
    successMessage.value = '';
};

// 加载智能合约
const loadContract = async () => {
    if (!web3.value) return;
    
    try {
        // 从编译部署后的JSON文件中获取合约数据
        const response = await fetch('/contracts/PropertyContract.json');
        if (!response.ok) {
            throw new Error('获取合约文件失败');
        }
        const contractData = await response.json();
        
        // 提取ABI和合约地址
        const abi = contractData.abi;
        contractAddress = contractData.networks['5777'].address; // 5777是Ganache的网络ID
        
        // 创建合约实例
        propertyContract = new web3.value.eth.Contract(abi, contractAddress);
        console.log('智能合约加载成功，合约地址:', contractAddress);
    } catch (error) {
        console.error('加载智能合约失败:', error);
    }
};

// 处理图片上传
const handleImageUpload = (event) => {
    const files = event.target.files;
    if (files.length > 0) {
        // 限制最多上传3张图片
        const remainingSlots = 3 - formData.value.images.length;
        if (remainingSlots <= 0) {
            console.error('最多只能上传3张图片');
            return;
        }
        
        // 计算实际可以上传的图片数量
        const uploadCount = Math.min(files.length, remainingSlots);
        
        for (let i = 0; i < uploadCount; i++) {
            const file = files[i];
            if (file.type.startsWith('image/')) {
                // 限制文件大小为2MB
                if (file.size > 2 * 1024 * 1024) {
                    console.error('文件大小超过2MB');
                    continue;
                }
                
                const reader = new FileReader();
                reader.onload = (e) => {
                    formData.value.images.push(e.target.result);
                    previewImages.value.push(e.target.result);
                    console.log('图片转换为base64成功，共', formData.value.images.length, '张');
                };
                reader.readAsDataURL(file);
            }
        }
    }
};

// 移除图片
const removeImage = (index) => {
    // 从预览列表中移除
    previewImages.value.splice(index, 1);
    // 更新表单数据
    formData.value.images.splice(index, 1);
    console.log('图片已移除，剩余', previewImages.value.length, '张');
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

// 编辑房源
const editProperty = (property) => {
    console.log('编辑房源:', property);
    editingProperty.value = property;
    // 填充表单数据
    editFormData.value = {
        title: property.title,
        area: property.area,
        address: property.address,
        description: property.description,
        houseType: property.house_type,
        areaSize: property.area_size.toString(),
        direction: property.direction,
        decoration: property.decoration,
        rent: property.rent.toString(),
        deposit: property.deposit.toString(),
        airConditioner: property.air_conditioner,
        refrigerator: property.refrigerator,
        washer: property.washer,
        tv: property.tv,
        wifi: property.wifi,
        parking: property.parking,
        gas: property.gas,
        waterHeater: property.water_heater,
        images: parseImages(property.images)
    };
    console.log('填充表单数据:', editFormData.value);
    // 填充图片预览
    editPreviewImages.value = parseImages(property.images);
    // 打开编辑模态框
    showEditModal.value = true;
};

// 关闭编辑模态框
const closeEditModal = () => {
    showEditModal.value = false;
    editingProperty.value = null;
    // 重置表单
    resetEditForm();
};

// 重置编辑表单
const resetEditForm = () => {
    editFormData.value = {
        title: '',
        area: '',
        address: '',
        description: '',
        houseType: '',
        areaSize: '',
        direction: '',
        decoration: '',
        rent: '',
        deposit: '',
        rentType: '',
        airConditioner: false,
        refrigerator: false,
        washer: false,
        tv: false,
        wifi: false,
        parking: false,
        gas: false,
        waterHeater: false,
        images: []
    };
    editPreviewImages.value = [];
    editErrorMessage.value = '';
    editSuccessMessage.value = '';
};

// 处理编辑图片上传
const handleEditImageUpload = (event) => {
    const files = event.target.files;
    if (files.length > 0) {
        // 限制最多上传3张图片
        const remainingSlots = 3 - editFormData.value.images.length;
        if (remainingSlots <= 0) {
            console.error('最多只能上传3张图片');
            return;
        }
        
        // 计算实际可以上传的图片数量
        const uploadCount = Math.min(files.length, remainingSlots);
        
        for (let i = 0; i < uploadCount; i++) {
            const file = files[i];
            if (file.type.startsWith('image/')) {
                // 限制文件大小为2MB
                if (file.size > 2 * 1024 * 1024) {
                    console.error('文件大小超过2MB');
                    continue;
                }
                
                const reader = new FileReader();
                reader.onload = (e) => {
                    editFormData.value.images.push(e.target.result);
                    editPreviewImages.value.push(e.target.result);
                    console.log('图片转换为base64成功，共', editFormData.value.images.length, '张');
                };
                reader.readAsDataURL(file);
            }
        }
    }
};

// 移除编辑图片
const removeEditImage = (index) => {
    // 从预览列表中移除
    editPreviewImages.value.splice(index, 1);
    // 更新表单数据
    editFormData.value.images.splice(index, 1);
    console.log('图片已移除，剩余', editPreviewImages.value.length, '张');
};

// 确认删除房源
const confirmDeleteProperty = (property) => {
    propertyToDelete.value = property;
    showDeleteModal.value = true;
};

// 关闭删除确认模态框
const closeDeleteModal = () => {
    showDeleteModal.value = false;
    propertyToDelete.value = null;
};

// 删除房源
const deleteProperty = async () => {
    if (!propertyToDelete.value) return;
    
    isDeleteLoading.value = true;
    
    try {
        // 调用后端API删除房源
        const response = await fetch(`http://localhost:8080/api/properties/delete/${propertyToDelete.value.id}`, {
            method: 'DELETE'
        });
        
        const result = await response.json();
        
        if (result.code === 200) {
            // 重新获取房源列表
            await fetchProperties();
            // 关闭删除确认模态框
            closeDeleteModal();
            // 显示成功信息
            alert('房源删除成功');
        } else {
            alert('删除房源失败: ' + result.message);
        }
    } catch (error) {
        console.error('删除房源失败:', error);
        alert('删除房源失败，请稍后重试');
    } finally {
        isDeleteLoading.value = false;
    }
};

// 处理搜索
const handleSearch = () => {
    filterProperties();
};

// 按状态过滤
const filterByStatus = (status) => {
    selectedStatus.value = status;
    filterProperties();
};

// 过滤房源
const filterProperties = () => {
    let filtered = [...properties.value];
    
    // 按关键词搜索
    if (searchKeyword.value) {
        const keyword = searchKeyword.value.toLowerCase();
        filtered = filtered.filter(property => 
            property.title.toLowerCase().includes(keyword) ||
            property.address.toLowerCase().includes(keyword) ||
            property.description.toLowerCase().includes(keyword)
        );
    }
    
    // 按状态过滤
    if (selectedStatus.value !== 'all') {
        filtered = filtered.filter(property => property.status === selectedStatus.value);
    }
    
    filteredProperties.value = filtered;
    updatePagination();
};

// 更新分页信息
const updatePagination = () => {
    currentPage.value = 1;
    totalPages.value = Math.ceil(filteredProperties.value.length / itemsPerPage.value);
};

// 获取当前页的房源
const getCurrentPageItems = () => {
    const startIndex = (currentPage.value - 1) * itemsPerPage.value;
    const endIndex = startIndex + itemsPerPage.value;
    return filteredProperties.value.slice(startIndex, endIndex);
};

// 切换页码
const changePage = (page) => {
    if (page >= 1 && page <= totalPages.value) {
        currentPage.value = page;
    }
};

// 验证编辑表单
const validateEditForm = () => {
    if (!editFormData.value.title) {
        editErrorMessage.value = '请输入房源标题';
        return false;
    }
    if (!editFormData.value.area) {
        editErrorMessage.value = '请选择所在区域';
        return false;
    }
    if (!editFormData.value.address) {
        editErrorMessage.value = '请输入详细地址';
        return false;
    }
    if (!editFormData.value.houseType) {
        editErrorMessage.value = '请选择户型';
        return false;
    }
    if (!editFormData.value.areaSize) {
        editErrorMessage.value = '请输入建筑面积';
        return false;
    }
    if (!editFormData.value.direction) {
        editErrorMessage.value = '请选择朝向';
        return false;
    }
    if (!editFormData.value.decoration) {
        editErrorMessage.value = '请选择装修情况';
        return false;
    }
    if (!editFormData.value.rent) {
        editErrorMessage.value = '请输入租金';
        return false;
    }
    if (!editFormData.value.deposit) {
        editErrorMessage.value = '请输入押金';
        return false;
    }
    
    return true;
};

// 提交编辑房源
const submitEditProperty = async () => {
    // 验证表单
    if (!validateEditForm()) {
        return;
    }
    
    isEditLoading.value = true;
    editErrorMessage.value = '';
    editSuccessMessage.value = '';
    
    try {
        // 构建更新的房源数据
        const propertyData = {
            id: editingProperty.value.id,
            landlord_id: editingProperty.value.landlord_id,
            blockchain_address: editingProperty.value.blockchain_address,
            title: editFormData.value.title,
            area: editFormData.value.area,
            address: editFormData.value.address,
            description: editFormData.value.description,
            house_type: editFormData.value.houseType,
            area_size: parseFloat(editFormData.value.areaSize),
            direction: editFormData.value.direction,
            decoration: editFormData.value.decoration,
            rent: parseFloat(editFormData.value.rent),
            deposit: parseFloat(editFormData.value.deposit),
            air_conditioner: editFormData.value.airConditioner,
            refrigerator: editFormData.value.refrigerator,
            washer: editFormData.value.washer,
            tv: editFormData.value.tv,
            wifi: editFormData.value.wifi,
            parking: editFormData.value.parking,
            gas: editFormData.value.gas,
            water_heater: editFormData.value.waterHeater,
            images: JSON.stringify(editFormData.value.images)
        };
        
        // 调用后端API更新房源
        const response = await fetch('http://localhost:8080/api/properties/update', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(propertyData)
        });
        
        const result = await response.json();
        
        if (result.code === 200) {
            // 调用智能合约上链
            if (web3Connected.value && propertyContract) {
                try {
                    // 计算数据哈希（与后端保持一致）
                    const dataToHash = propertyData.title + propertyData.area + propertyData.address + 
                        propertyData.house_type + propertyData.area_size + propertyData.direction + 
                        propertyData.decoration + propertyData.rent + propertyData.deposit + 
                        propertyData.rent_type + editingProperty.value.landlord_id + editingProperty.value.blockchain_address;
                    
                    // 调用合约更新房源
                    const tx = await propertyContract.methods.updateProperty(editingProperty.value.id, result.data.data_hash)
                        .send({ 
                            from: currentAccount.value,
                            gas: 3000000 // 增加gas限制
                        });
                    
                    console.log('智能合约上链成功:', tx.transactionHash);
                    
                    // 将交易哈希存储到数据库
                    try {
                        const updateResponse = await fetch('http://localhost:8080/api/properties/update-transaction', {
                            method: 'POST',
                            headers: {
                                'Content-Type': 'application/json'
                            },
                            body: JSON.stringify({
                                data_hash: result.data.data_hash,
                                transaction_hash: tx.transactionHash
                            })
                        });
                        const updateResult = await updateResponse.json();
                        if (updateResult.code === 200) {
                            console.log('交易哈希存储成功');
                        } else {
                            console.error('交易哈希存储失败:', updateResult.message);
                        }
                    } catch (error) {
                        console.error('存储交易哈希失败:', error);
                    }
                } catch (error) {
                    console.error('智能合约上链失败:', error);
                    // 上链失败不影响房源更新，只是记录错误
                }
            }
            
            editSuccessMessage.value = '编辑房源成功';
            // 重新获取房源列表
            await fetchProperties();
            // 关闭编辑模态框
            setTimeout(() => {
                closeEditModal();
            }, 1500);
        } else {
            editErrorMessage.value = '编辑房源失败: ' + result.message;
        }
    } catch (error) {
        console.error('编辑房源失败:', error);
        editErrorMessage.value = '编辑房源失败，请稍后重试';
    } finally {
        isEditLoading.value = false;
    }
};

// 映射函数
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

const getDecorationText = (decoration) => {
    const decorationMap = {
        'rough': '毛坯',
        'simple': '简装',
        'medium': '中装',
        'luxury': '精装'
    };
    return decorationMap[decoration] || decoration;
};



const getStatusText = (status) => {
    const statusMap = {
        'pending': '待审核',
        'published': '空置',
        'rented': '已出租',
        'rejected': '未通过'
    };
    return statusMap[status] || status;
};

// 解析图片数据
const parseImages = (imagesData) => {
    if (!imagesData) return [];
    try {
        // 尝试解析为JSON数组（与参考页面一致）
        const images = JSON.parse(imagesData);
        return Array.isArray(images) ? images : [];
    } catch (error) {
        console.error('解析图片数据失败:', error);
        return [];
    }
};

// 获取房源列表
const fetchProperties = async () => {
    loadingProperties.value = true;
    try {
        // 从localStorage获取用户信息
        const userInfoStr = localStorage.getItem('userInfo');
        if (!userInfoStr) {
            console.error('用户未登录');
            loadingProperties.value = false;
            return;
        }
        
        const userInfo = JSON.parse(userInfoStr);
        const landlordId = userInfo.id;
        
        const response = await fetch(`http://localhost:8080/api/properties?landlord_id=${landlordId}`);
        if (!response.ok) {
            throw new Error('获取房源列表失败');
        }
        const data = await response.json();
        if (data.code === 200) {
            properties.value = data.data || [];
            console.log('获取房源列表成功，共', properties.value.length, '条');
            // 过滤房源
            filterProperties();
        } else {
            console.error('获取房源列表失败:', data.message);
        }
    } catch (error) {
        console.error('获取房源列表失败:', error);
    } finally {
        loadingProperties.value = false;
    }
};

// 提交添加房源
const submitAddProperty = async () => {
    // 验证表单
    if (!validateForm()) {
        return;
    }
    
    isLoading.value = true;
    errorMessage.value = '';
    successMessage.value = '';
    
    try {
        // 从localStorage获取用户信息
        const userInfoStr = localStorage.getItem('userInfo');
        if (!userInfoStr) {
            console.error('用户未登录');
            isLoading.value = false;
            return;
        }
        
        const userInfo = JSON.parse(userInfoStr);
        const landlordId = userInfo.id;
        
        // 构建房源数据，将图片数组转换为JSON字符串
        const propertyData = {
            landlord_id: landlordId,
            blockchain_address: currentAccount.value,
            title: formData.value.title,
            area: formData.value.area,
            address: formData.value.address,
            description: formData.value.description,
            house_type: formData.value.houseType,
            area_size: parseFloat(formData.value.areaSize),
            direction: formData.value.direction,
            decoration: formData.value.decoration,
            rent: parseFloat(formData.value.rent),
            deposit: parseFloat(formData.value.deposit),
            air_conditioner: formData.value.airConditioner,
            refrigerator: formData.value.refrigerator,
            washer: formData.value.washer,
            tv: formData.value.tv,
            wifi: formData.value.wifi,
            parking: formData.value.parking,
            gas: formData.value.gas,
            water_heater: formData.value.waterHeater,
            images: JSON.stringify(formData.value.images)
        };
        
        // 调用后端API添加房源
        const response = await fetch('http://localhost:8080/api/properties/add', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(propertyData)
        });
        
        const result = await response.json();
        
        if (result.code === 200) {
            // 调用智能合约上链
            if (web3Connected.value && propertyContract) {
                try {
                    // 计算数据哈希（与后端保持一致）
                    const dataToHash = propertyData.title + propertyData.area + propertyData.address + 
                        propertyData.house_type + propertyData.area_size + propertyData.direction + 
                        propertyData.decoration + propertyData.rent + propertyData.deposit + 
                        propertyData.rent_type + propertyData.landlord_id + propertyData.blockchain_address;
                    
                    // 调用合约创建房源
                    const tx = await propertyContract.methods.createProperty(result.data.data_hash)
                        .send({ 
                            from: currentAccount.value,
                            gas: 3000000 // 增加gas限制
                        });
                    
                    console.log('智能合约上链成功:', tx.transactionHash);
                    
                    // 将交易哈希存储到数据库
                    try {
                        const updateResponse = await fetch('http://localhost:8080/api/properties/update-transaction', {
                            method: 'POST',
                            headers: {
                                'Content-Type': 'application/json'
                            },
                            body: JSON.stringify({
                                data_hash: result.data.data_hash,
                                transaction_hash: tx.transactionHash
                            })
                        });
                        const updateResult = await updateResponse.json();
                        if (updateResult.code === 200) {
                            console.log('交易哈希存储成功');
                        } else {
                            console.error('交易哈希存储失败:', updateResult.message);
                        }
                    } catch (error) {
                        console.error('存储交易哈希失败:', error);
                    }
                } catch (error) {
                    console.error('智能合约上链失败:', error);
                    // 上链失败不影响房源添加，只是记录错误
                }
            }
            
            successMessage.value = '添加房源成功，等待审核';
            setTimeout(async () => {
                closeAddPropertyModal();
                // 重新获取房源列表
                await fetchProperties();
            }, 2000);
        } else {
            errorMessage.value = result.message;
        }
    } catch (error) {
        console.error('添加房源失败:', error);
        errorMessage.value = '添加房源失败，请稍后重试';
    } finally {
        isLoading.value = false;
    }
};

// 更新押金
const updateDeposit = () => {
    if (formData.value.rent) {
        formData.value.deposit = formData.value.rent;
    } else {
        formData.value.deposit = '';
    }
};

// 验证表单
const validateForm = () => {
    if (!formData.value.title) {
        errorMessage.value = '请输入房源标题';
        return false;
    }
    if (!formData.value.area) {
        errorMessage.value = '请选择所在区域';
        return false;
    }
    if (!formData.value.address) {
        errorMessage.value = '请输入详细地址';
        return false;
    }
    if (!formData.value.description) {
        errorMessage.value = '请输入详细描述';
        return false;
    }
    if (!formData.value.houseType) {
        errorMessage.value = '请选择户型';
        return false;
    }
    if (!formData.value.areaSize || parseFloat(formData.value.areaSize) <= 0) {
        errorMessage.value = '请输入有效的建筑面积';
        return false;
    }
    if (!formData.value.direction) {
        errorMessage.value = '请选择朝向';
        return false;
    }
    if (!formData.value.decoration) {
        errorMessage.value = '请选择装修情况';
        return false;
    }
    if (!formData.value.rent || parseFloat(formData.value.rent) < 1) {
        errorMessage.value = '租金必须大于等于1';
        return false;
    }
    return true;
};

// 组件挂载时加载合约和获取房源列表
onMounted(async () => {
    // 加载合约
    loadContract();
    // 获取房源列表
    await fetchProperties();
});
</script>