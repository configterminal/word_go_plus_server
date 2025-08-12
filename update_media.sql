-- 更新用户头像
UPDATE users SET avatar = '/static/source/defalt_head_imag/defalt_1.webp' WHERE id = 1;
UPDATE users SET avatar = '/static/source/defalt_head_imag/defalt_2.webp' WHERE id = 2;
UPDATE users SET avatar = '/static/source/defalt_head_imag/defalt_3.webp' WHERE id = 3;
UPDATE users SET avatar = '/static/source/defalt_head_imag/defalt_1.webp' WHERE id = 4;

-- 更新AI3D模型缩略图
UPDATE ai3_d_models SET thumbnail_url = '/static/models/models_image/model_1.webp' WHERE id = 1;
UPDATE ai3_d_models SET thumbnail_url = '/static/models/models_image/model_2.webp' WHERE id = 2;
UPDATE ai3_d_models SET thumbnail_url = '/static/models/models_image/model_3.webp' WHERE id = 3;

-- 更新AI3D模型输出文件
UPDATE ai3_d_models SET output_url = '/static/models/Anchor.glb' WHERE id = 1;
UPDATE ai3_d_models SET output_url = '/static/models/Anne.glb' WHERE id = 2;
UPDATE ai3_d_models SET output_url = '/static/models/Axe.glb' WHERE id = 3;

-- 显示更新结果
SELECT 'Users updated:' as info;
SELECT id, username, avatar FROM users ORDER BY id;

SELECT 'AI3D Models updated:' as info;
SELECT id, title, thumbnail_url, output_url FROM ai3_d_models ORDER BY id;
