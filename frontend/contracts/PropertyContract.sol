// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract PropertyContract {
    // 房源状态枚举
    enum PropertyStatus {
        Pending,    // 待审核
        Published,  // 已发布（空置）
        Rented,     // 已出租
        Rejected    // 未通过
    }

    // 房源结构体
    struct Property {
        uint256 id;
        address landlord;
        string dataHash;
        PropertyStatus status;
        uint256 timestamp;
        bool exists;
    }

    // 房源ID计数器
    uint256 private propertyIdCounter;
    
    // 房源映射，通过ID映射到房源信息
    mapping(uint256 => Property) private properties;
    
    // 房东房源映射，通过房东地址映射到其所有房源ID
    mapping(address => uint256[]) private landlordProperties;

    // 事件
    event PropertyCreated(uint256 indexed id, address indexed landlord, string dataHash, PropertyStatus status, uint256 timestamp);
    event PropertyUpdated(uint256 indexed id, address indexed landlord, string dataHash, uint256 timestamp);
    event PropertyStatusUpdated(uint256 indexed id, PropertyStatus oldStatus, PropertyStatus newStatus, uint256 timestamp);

    // 创建房源
    function createProperty(string memory _dataHash) external returns (uint256) {
        propertyIdCounter++;
        uint256 propertyId = propertyIdCounter;
        
        properties[propertyId] = Property({
            id: propertyId,
            landlord: msg.sender,
            dataHash: _dataHash,
            status: PropertyStatus.Pending,
            timestamp: block.timestamp,
            exists: true
        });
        
        landlordProperties[msg.sender].push(propertyId);
        
        emit PropertyCreated(propertyId, msg.sender, _dataHash, PropertyStatus.Pending, block.timestamp);
        return propertyId;
    }

    // 更新房源
    function updateProperty(uint256 _propertyId, string memory _dataHash) external {
        require(properties[_propertyId].exists, "Property does not exist");
        require(properties[_propertyId].landlord == msg.sender, "Only landlord can update property");
        
        properties[_propertyId].dataHash = _dataHash;
        properties[_propertyId].timestamp = block.timestamp;
        
        emit PropertyUpdated(_propertyId, msg.sender, _dataHash, block.timestamp);
    }

    // 更新房源状态
    function updatePropertyStatus(uint256 _propertyId, PropertyStatus _newStatus) external {
        require(properties[_propertyId].exists, "Property does not exist");
        
        PropertyStatus oldStatus = properties[_propertyId].status;
        properties[_propertyId].status = _newStatus;
        properties[_propertyId].timestamp = block.timestamp;
        
        emit PropertyStatusUpdated(_propertyId, oldStatus, _newStatus, block.timestamp);
    }

    // 获取房源信息
    function getProperty(uint256 _propertyId) external view returns (
        uint256 id,
        address landlord,
        string memory dataHash,
        PropertyStatus status,
        uint256 timestamp
    ) {
        require(properties[_propertyId].exists, "Property does not exist");
        
        Property memory property = properties[_propertyId];
        return (
            property.id,
            property.landlord,
            property.dataHash,
            property.status,
            property.timestamp
        );
    }

    // 获取房东的所有房源ID
    function getLandlordProperties() external view returns (uint256[] memory) {
        return landlordProperties[msg.sender];
    }

    // 验证房源数据哈希
    function verifyProperty(uint256 _propertyId, string memory _dataHash) external view returns (bool) {
        require(properties[_propertyId].exists, "Property does not exist");
        return keccak256(abi.encodePacked(properties[_propertyId].dataHash)) == keccak256(abi.encodePacked(_dataHash));
    }
}
