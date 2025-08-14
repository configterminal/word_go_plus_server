/**
 * 3D模型查看器模块
 * 基于Babylon.js实现，支持模型加载、交互查看等功能
 */

class ModelViewer {
    constructor(canvasId) {
        this.canvas = document.getElementById(canvasId);
        this.engine = null;
        this.scene = null;
        this.camera = null;
        this.light = null;
        this.model = null;
        this.isInitialized = false;
        this.currentModelUrl = null;
        
        // 相机设置
        this.cameraSettings = {
            alpha: 0,
            beta: Math.PI / 3,
            radius: 10,
            target: BABYLON.Vector3.Zero()
        };
        
        // 渲染设置
        this.renderSettings = {
            wireframe: false,
            showNormals: false,
            showBoundingBox: false
        };
        
        // 光照设置
        this.lightSettings = {
            intensity: 1.0,
            ambientIntensity: 0.3,
            shadows: true
        };
        
        this.init();
    }
    
    /**
     * 初始化Babylon.js引擎和场景
     */
    init() {
        try {
            // 检查Babylon.js是否可用
            if (typeof BABYLON === 'undefined') {
                throw new Error('Babylon.js未加载，请检查网络连接或刷新页面');
            }
            
            // 创建Babylon.js引擎
            this.engine = new BABYLON.Engine(this.canvas, true, {
                preserveDrawingBuffer: true,
                stencil: true
            });
            
            // 创建场景
            this.scene = new BABYLON.Scene(this.engine);
            
            // 设置相机
            this.setupCamera();
            
            // 设置光照
            this.setupLighting();
            
            // 设置环境
            this.setupEnvironment();
            
            // 设置渲染循环
            this.setupRenderLoop();
            
            // 设置事件监听
            this.setupEventListeners();
            
            this.isInitialized = true;
            console.log('ModelViewer初始化成功');
            
        } catch (error) {
            console.error('ModelViewer初始化失败:', error);
            this.showInitError(error.message);
        }
    }
    
    /**
     * 显示初始化错误
     */
    showInitError(message) {
        const errorDiv = document.createElement('div');
        errorDiv.style.cssText = `
            position: absolute;
            top: 50%;
            left: 50%;
            transform: translate(-50%, -50%);
            background: #f8d7da;
            color: #721c24;
            padding: 20px;
            border: 1px solid #f5c6cb;
            border-radius: 8px;
            z-index: 1000;
            text-align: center;
            max-width: 300px;
        `;
        
        errorDiv.innerHTML = `
            <h4>3D查看器初始化失败</h4>
            <p>${message}</p>
            <button onclick="this.parentElement.remove()" style="
                background: #dc3545;
                color: white;
                border: none;
                padding: 6px 12px;
                border-radius: 4px;
                cursor: pointer;
                margin-top: 10px;
            ">关闭</button>
        `;
        
        this.canvas.parentElement.appendChild(errorDiv);
    }
    
    /**
     * 设置相机
     */
    setupCamera() {
        // 创建轨道相机
        this.camera = new BABYLON.ArcRotateCamera(
            "camera",
            this.cameraSettings.alpha,
            this.cameraSettings.beta,
            this.cameraSettings.radius,
            this.cameraSettings.target,
            this.scene
        );
        
        // 相机设置
        this.camera.lowerRadiusLimit = 1;
        this.camera.upperRadiusLimit = 50;
        this.camera.lowerBetaLimit = 0.1;
        this.camera.upperBetaLimit = Math.PI - 0.1;
        this.camera.wheelDeltaPercentage = 0.01;
        this.camera.panningSensibility = 1000;
        this.camera.attachControl(this.canvas, true);
        
        // 设置相机初始位置
        this.resetCamera();
    }
    
    /**
     * 设置光照
     */
    setupLighting() {
        // 环境光
        const ambientLight = new BABYLON.HemisphericLight(
            "ambientLight",
            new BABYLON.Vector3(0, 1, 0),
            this.scene
        );
        ambientLight.intensity = this.lightSettings.ambientIntensity;
        ambientLight.diffuse = new BABYLON.Color3(1, 1, 1);
        ambientLight.specular = new BABYLON.Color3(0.5, 0.5, 0.5);
        ambientLight.groundColor = new BABYLON.Color3(0.2, 0.2, 0.3);
        
        // 主光源
        this.light = new BABYLON.DirectionalLight(
            "mainLight",
            new BABYLON.Vector3(-1, -2, -1),
            this.scene
        );
        this.light.intensity = this.lightSettings.intensity;
        this.light.position = new BABYLON.Vector3(20, 40, 20);
        
        // 阴影设置
        if (this.lightSettings.shadows) {
            this.light.shadowMinZ = 1;
            this.light.shadowMaxZ = 100;
            this.light.shadowFrustumSize = 50;
            
            const shadowGenerator = new BABYLON.ShadowGenerator(1024, this.light);
            shadowGenerator.useBlurExponentialShadowMap = true;
            shadowGenerator.blurKernel = 32;
            this.shadowGenerator = shadowGenerator;
        }
    }
    
    /**
     * 设置环境
     */
    setupEnvironment() {
        // 设置背景色
        this.scene.clearColor = new BABYLON.Color4(0.95, 0.95, 0.95, 1);
        
        // 添加网格辅助线
        const grid = BABYLON.MeshBuilder.CreateGround("grid", {
            width: 20,
            height: 20,
            subdivisions: 20
        }, this.scene);
        
        const gridMaterial = new BABYLON.GridMaterial("gridMaterial", this.scene);
        gridMaterial.gridRatio = 1;
        gridMaterial.opacity = 0.3;
        gridMaterial.mainColor = new BABYLON.Color3(0.5, 0.5, 0.5);
        gridMaterial.lineColor = new BABYLON.Color3(0.3, 0.3, 0.3);
        grid.material = gridMaterial;
        
        // 添加坐标轴
        const axisX = BABYLON.MeshBuilder.CreateLines("axisX", {
            points: [
                new BABYLON.Vector3(0, 0, 0),
                new BABYLON.Vector3(5, 0, 0)
            ]
        }, this.scene);
        axisX.color = new BABYLON.Color3(1, 0, 0);
        
        const axisY = BABYLON.MeshBuilder.CreateLines("axisY", {
            points: [
                new BABYLON.Vector3(0, 0, 0),
                new BABYLON.Vector3(0, 5, 0)
            ]
        }, this.scene);
        axisY.color = new BABYLON.Color3(0, 1, 0);
        
        const axisZ = BABYLON.MeshBuilder.CreateLines("axisZ", {
            points: [
                new BABYLON.Vector3(0, 0, 0),
                new BABYLON.Vector3(0, 0, 5)
            ]
        }, this.scene);
        axisZ.color = new BABYLON.Color3(0, 0, 1);
    }
    
    /**
     * 设置渲染循环
     */
    setupRenderLoop() {
        this.engine.runRenderLoop(() => {
            this.scene.render();
        });
    }
    
    /**
     * 设置事件监听
     */
    setupEventListeners() {
        // 窗口大小改变时调整canvas大小
        window.addEventListener('resize', () => {
            this.engine.resize();
        });
        
        // 鼠标事件
        this.canvas.addEventListener('wheel', (e) => {
            e.preventDefault();
        });
    }
    
    /**
     * 加载3D模型
     */
    async loadModel(modelUrl, modelInfo = {}) {
        // 检查初始化状态，如果未初始化或引擎/场景丢失，则重新初始化
        if (!this.isInitialized || !this.engine || !this.scene) {
            console.log('ModelViewer需要重新初始化...');
            this.reinitialize();
            
            // 等待重新初始化完成
            let retryCount = 0;
            while (!this.isInitialized && retryCount < 10) {
                await new Promise(resolve => setTimeout(resolve, 100));
                retryCount++;
            }
            
            if (!this.isInitialized) {
                console.error('ModelViewer重新初始化失败');
                return false;
            }
        }
        
        try {
            // 清除之前的模型
            this.clearModel();
            
            // 显示加载状态
            this.showLoadingState();
            
            // 加载模型
            const result = await BABYLON.SceneLoader.ImportMeshAsync(
                "",
                "",
                modelUrl,
                this.scene
            );
            
            if (result.meshes.length > 0) {
                this.model = result.meshes[0];
                this.currentModelUrl = modelUrl;
                
                // 设置模型属性
                this.setupModel();
                
                // 更新模型信息
                this.updateModelInfo(modelInfo);
                
                // 隐藏加载状态
                this.hideLoadingState();
                
                console.log('模型加载成功:', modelUrl);
                return true;
            } else {
                throw new Error('模型加载失败：没有找到网格');
            }
            
        } catch (error) {
            console.error('模型加载失败:', error);
            this.hideLoadingState();
            this.showErrorState('模型加载失败，请检查文件格式');
            return false;
        }
    }
    
    /**
     * 设置模型属性
     */
    setupModel() {
        if (!this.model) return;
        
        try {
            // 计算模型边界框 - 兼容不同版本的Babylon.js
            let boundingBox;
            if (this.model.getHierarchyBoundingBoxes) {
                boundingBox = this.model.getHierarchyBoundingBoxes();
            } else if (this.model.getBoundingInfo) {
                boundingBox = this.model.getBoundingInfo();
            } else {
                // 如果都没有，使用默认值
                console.warn('无法获取模型边界框，使用默认相机设置');
                this.camera.radius = 10;
                this.camera.target = BABYLON.Vector3.Zero();
                this.setupModelMaterials();
                return;
            }
            
            const min = boundingBox.min || boundingBox.boundingBox.min;
            const max = boundingBox.max || boundingBox.boundingBox.max;
            
            if (!min || !max) {
                console.warn('边界框数据无效，使用默认相机设置');
                this.camera.radius = 10;
                this.camera.target = BABYLON.Vector3.Zero();
                this.setupModelMaterials();
                return;
            }
            
            // 计算模型中心点
            const center = new BABYLON.Vector3(
                (min.x + max.x) / 2,
                (min.y + max.y) / 2,
                (min.z + max.z) / 2
            );
            
            // 计算模型大小
            const size = new BABYLON.Vector3(
                max.x - min.x,
                max.y - min.y,
                max.z - min.z
            );
            
            // 优化相机位置和模型居中
            this.centerModel(center, size);
            
            // 应用阴影
            if (this.shadowGenerator && this.model) {
                this.shadowGenerator.addShadowCaster(this.model, true);
            }
            
            // 设置模型材质
            this.setupModelMaterials();
            
            console.log('模型居中设置完成:', {
                center: center.toString(),
                size: size.toString(),
                cameraRadius: this.camera.radius,
                cameraTarget: this.camera.target.toString()
            });
            
        } catch (error) {
            console.warn('设置模型时出错，使用默认设置:', error);
            this.camera.radius = 10;
            this.camera.target = BABYLON.Vector3.Zero();
            this.setupModelMaterials();
        }
    }
    
    /**
     * 优化模型居中显示
     */
    centerModel(center, size) {
        if (!this.camera) return;
        
        // 计算最佳相机距离
        const maxDimension = Math.max(size.x, size.y, size.z);
        const minDimension = Math.min(size.x, size.y, size.z);
        
        // 根据模型比例调整相机距离
        let optimalRadius;
        if (maxDimension / minDimension > 5) {
            // 细长模型，增加相机距离
            optimalRadius = maxDimension * 2.5;
        } else if (maxDimension / minDimension < 0.5) {
            // 扁平模型，减少相机距离
            optimalRadius = maxDimension * 1.5;
        } else {
            // 正常比例模型
            optimalRadius = maxDimension * 2.2;
        }
        
        // 设置相机参数
        this.camera.radius = Math.max(optimalRadius, 5); // 最小距离5
        this.camera.target = center.clone();
        
        // 调整相机角度以获得更好的视角
        this.camera.alpha = 0; // 水平角度
        this.camera.beta = Math.PI / 3; // 垂直角度，稍微向下看
        
        // 确保相机限制合理
        this.camera.lowerRadiusLimit = Math.max(optimalRadius * 0.3, 2);
        this.camera.upperRadiusLimit = optimalRadius * 4;
        
        // 平滑相机移动
        this.camera.inertia = 0.9;
        this.camera.angularSensibilityX = 1000;
        this.camera.angularSensibilityY = 1000;
        
        // 重置相机到新位置
        this.camera.setPosition(
            center.x + optimalRadius * Math.sin(this.camera.alpha) * Math.cos(this.camera.beta),
            center.y + optimalRadius * Math.sin(this.camera.beta),
            center.z + optimalRadius * Math.cos(this.camera.alpha) * Math.cos(this.camera.beta)
        );
        
        console.log('相机位置优化完成:', {
            radius: this.camera.radius,
            target: this.camera.target.toString(),
            position: this.camera.position.toString()
        });
    }
    
    /**
     * 设置模型材质
     */
    setupModelMaterials() {
        if (!this.model) return;
        
        // 遍历所有子网格，设置材质
        this.model.getChildMeshes().forEach(mesh => {
            if (mesh.material) {
                // 启用PBR材质
                if (mesh.material instanceof BABYLON.PBRMaterial) {
                    mesh.material.metallic = 0.1;
                    mesh.material.roughness = 0.8;
                }
                
                // 设置材质属性
                mesh.material.backFaceCulling = false;
                mesh.material.alphaMode = BABYLON.Engine.ALPHA_COMBINE;
            }
        });
    }
    
    /**
     * 清除模型
     */
    clearModel() {
        if (this.model) {
            this.model.dispose();
            this.model = null;
        }
        this.currentModelUrl = null;
    }
    
    /**
     * 重置相机
     */
    resetCamera() {
        if (this.camera) {
            // 如果有模型，重新计算居中
            if (this.model) {
                try {
                    let boundingBox;
                    if (this.model.getHierarchyBoundingBoxes) {
                        boundingBox = this.model.getHierarchyBoundingBoxes();
                    } else if (this.model.getBoundingInfo) {
                        boundingBox = this.model.getBoundingInfo();
                    }
                    
                    if (boundingBox) {
                        const min = boundingBox.min || boundingBox.boundingBox.min;
                        const max = boundingBox.max || boundingBox.boundingBox.max;
                        
                        if (min && max) {
                            const center = new BABYLON.Vector3(
                                (min.x + max.x) / 2,
                                (min.y + max.y) / 2,
                                (min.z + max.z) / 2
                            );
                            const size = new BABYLON.Vector3(
                                max.x - min.x,
                                max.y - min.y,
                                max.z - min.z
                            );
                            this.centerModel(center, size);
                            return;
                        }
                    }
                } catch (error) {
                    console.warn('重新计算模型居中失败，使用默认设置:', error);
                }
            }
            
            // 使用默认设置
            this.camera.alpha = this.cameraSettings.alpha;
            this.camera.beta = this.cameraSettings.beta;
            this.camera.radius = this.cameraSettings.radius;
            this.camera.target = this.cameraSettings.target;
        }
    }
    
    /**
     * 切换线框模式
     */
    toggleWireframe() {
        if (!this.model) return;
        
        this.renderSettings.wireframe = !this.renderSettings.wireframe;
        
        this.model.getChildMeshes().forEach(mesh => {
            if (mesh.material) {
                mesh.material.wireframe = this.renderSettings.wireframe;
            }
        });
    }
    
    /**
     * 切换法线显示
     */
    toggleNormals() {
        if (!this.model) return;
        
        this.renderSettings.showNormals = !this.renderSettings.showNormals;
        
        this.model.getChildMeshes().forEach(mesh => {
            if (this.renderSettings.showNormals) {
                BABYLON.MeshBuilder.CreateLines("normals", {
                    points: this.getNormalLines(mesh)
                }, this.scene);
            } else {
                const normals = this.scene.getMeshByName("normals");
                if (normals) normals.dispose();
            }
        });
    }
    
    /**
     * 获取法线线条
     */
    getNormalLines(mesh) {
        const points = [];
        const positions = mesh.getVerticesData(BABYLON.VertexBuffer.PositionKind);
        const normals = mesh.getVerticesData(BABYLON.VertexBuffer.NormalKind);
        
        for (let i = 0; i < positions.length; i += 3) {
            const start = new BABYLON.Vector3(
                positions[i],
                positions[i + 1],
                positions[i + 2]
            );
            
            const normal = new BABYLON.Vector3(
                normals[i],
                normals[i + 1],
                normals[i + 2]
            );
            
            const end = start.add(normal.scale(0.5));
            
            points.push(start, end);
        }
        
        return points;
    }
    
    /**
     * 调整光照强度
     */
    adjustLighting(intensity) {
        if (this.light) {
            this.light.intensity = Math.max(0, Math.min(2, intensity));
        }
    }
    
    /**
     * 显示加载状态
     */
    showLoadingState() {
        // 安全检查：确保引擎和场景可用
        if (!this.engine || !this.scene) {
            console.warn('无法显示加载状态：引擎或场景未初始化');
            return;
        }
        
        try {
            // 创建加载提示
            const loadingText = new BABYLON.GUI.TextBlock();
            loadingText.text = "正在加载模型...";
            loadingText.color = "white";
            loadingText.fontSize = 24;
            
            const loadingRect = new BABYLON.GUI.Rectangle();
            loadingRect.width = 0.3;
            loadingRect.height = 0.1;
            loadingRect.cornerRadius = 10;
            loadingRect.color = "rgba(0,0,0,0.7)";
            loadingRect.addControl(loadingText);
            
            const advancedTexture = BABYLON.GUI.AdvancedDynamicTexture.CreateFullscreenUI("UI");
            advancedTexture.addControl(loadingRect);
            
            this.loadingUI = { text: loadingText, rect: loadingRect, texture: advancedTexture };
        } catch (error) {
            console.warn('创建加载UI失败:', error);
        }
    }
    
    /**
     * 隐藏加载状态
     */
    hideLoadingState() {
        if (this.loadingUI) {
            this.loadingUI.texture.dispose();
            this.loadingUI = null;
        }
    }
    
    /**
     * 显示错误状态
     */
    showErrorState(message) {
        // 安全检查：确保引擎和场景可用
        if (!this.engine || !this.scene) {
            console.warn('无法显示错误状态：引擎或场景未初始化');
            return;
        }
        
        try {
            // 创建错误提示
            const errorText = new BABYLON.GUI.TextBlock();
            errorText.text = message;
            errorText.color = "red";
            errorText.fontSize = 20;
            
            const errorRect = new BABYLON.GUI.Rectangle();
            errorRect.width = 0.4;
            errorRect.height = 0.15;
            errorRect.cornerRadius = 10;
            errorRect.color = "rgba(255,0,0,0.1)";
            errorRect.thickness = 2;
            errorRect.addControl(errorText);
            
            const advancedTexture = BABYLON.GUI.AdvancedDynamicTexture.CreateFullscreenUI("ErrorUI");
            advancedTexture.addControl(errorRect);
            
            this.errorUI = { text: errorText, rect: errorRect, texture: advancedTexture };
            
            // 3秒后自动隐藏
            setTimeout(() => {
                this.hideErrorState();
            }, 3000);
        } catch (error) {
            console.warn('创建错误UI失败:', error);
        }
    }
    
    /**
     * 隐藏错误状态
     */
    hideErrorState() {
        if (this.errorUI) {
            this.errorUI.texture.dispose();
            this.errorUI = null;
        }
    }
    
    /**
     * 更新模型信息
     */
    updateModelInfo(info) {
        // 这里可以更新UI中的模型信息
        if (window.updateModelInfo) {
            window.updateModelInfo(info);
        }
    }
    
    /**
     * 获取模型统计信息
     */
    getModelStats() {
        if (!this.model) return null;
        
        let totalVertices = 0;
        let totalFaces = 0;
        let totalMaterials = 0;
        const materials = new Set();
        
        this.model.getChildMeshes().forEach(mesh => {
            totalVertices += mesh.getTotalVertices();
            totalFaces += mesh.getTotalIndices() / 3;
            if (mesh.material) {
                materials.add(mesh.material.name || 'default');
            }
        });
        
        // 兼容不同版本的Babylon.js - 获取边界框信息
        let boundingBox = null;
        try {
            if (this.model.getHierarchyBoundingBoxes) {
                boundingBox = this.model.getHierarchyBoundingBoxes();
            } else if (this.model.getBoundingInfo) {
                boundingBox = this.model.getBoundingInfo();
            }
        } catch (error) {
            console.warn('获取边界框信息失败:', error);
        }
        
        return {
            vertices: totalVertices,
            faces: Math.floor(totalFaces),
            materials: materials.size,
            boundingBox: boundingBox
        };
    }
    
    /**
     * 截图
     */
    takeScreenshot() {
        if (!this.engine) return null;
        
        return this.engine.createScreenshot();
    }
    
    /**
     * 销毁查看器
     */
    dispose() {
        if (this.model) {
            this.clearModel();
        }
        
        if (this.scene) {
            this.scene.dispose();
            this.scene = null;
        }
        
        if (this.engine) {
            this.engine.dispose();
            this.engine = null;
        }
        
        // 清理UI元素
        if (this.loadingUI) {
            this.hideLoadingState();
        }
        if (this.errorUI) {
            this.hideErrorState();
        }
        
        this.isInitialized = false;
        console.log('ModelViewer已销毁');
    }
    
    /**
     * 重新初始化查看器
     */
    reinitialize() {
        if (this.isInitialized) {
            console.log('ModelViewer已经初始化，无需重新初始化');
            return;
        }
        
        try {
            console.log('重新初始化ModelViewer...');
            this.init();
        } catch (error) {
            console.error('重新初始化失败:', error);
        }
    }
    
    /**
     * 手动调整模型居中
     */
    adjustModelCentering() {
        if (!this.model || !this.camera) return;
        
        try {
            let boundingBox;
            if (this.model.getHierarchyBoundingBoxes) {
                boundingBox = this.model.getHierarchyBoundingBoxes();
            } else if (this.model.getBoundingInfo) {
                boundingBox = this.model.getBoundingInfo();
            }
            
            if (boundingBox) {
                const min = boundingBox.min || boundingBox.boundingBox.min;
                const max = boundingBox.max || boundingBox.boundingBox.max;
                
                if (min && max) {
                    const center = new BABYLON.Vector3(
                        (min.x + max.x) / 2,
                        (min.y + max.y) / 2,
                        (min.z + max.z) / 2
                    );
                    const size = new BABYLON.Vector3(
                        max.x - min.x,
                        max.y - min.y,
                        max.z - min.z
                    );
                    
                    this.centerModel(center, size);
                    console.log('手动调整模型居中完成');
                }
            }
        } catch (error) {
            console.warn('手动调整模型居中失败:', error);
        }
    }
    
    /**
     * 获取当前模型信息
     */
    getModelInfo() {
        if (!this.model) return null;
        
        try {
            let boundingBox;
            if (this.model.getHierarchyBoundingBoxes) {
                boundingBox = this.model.getHierarchyBoundingBoxes();
            } else if (this.model.getBoundingInfo) {
                boundingBox = this.model.getBoundingInfo();
            }
            
            if (boundingBox) {
                const min = boundingBox.min || boundingBox.boundingBox.min;
                const max = boundingBox.max || boundingBox.boundingBox.max;
                
                if (min && max) {
                    return {
                        center: new BABYLON.Vector3(
                            (min.x + max.x) / 2,
                            (min.y + max.y) / 2,
                            (min.z + max.z) / 2
                        ),
                        size: new BABYLON.Vector3(
                            max.x - min.x,
                            max.y - min.y,
                            max.z - min.z
                        ),
                        bounds: { min, max }
                    };
                }
            }
        } catch (error) {
            console.warn('获取模型信息失败:', error);
        }
        
        return null;
    }
}

// 导出到全局作用域
window.ModelViewer = ModelViewer;
