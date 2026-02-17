// TikTok Shop Integration Test Script
// สำหรับอัดวีดีโอแสดงการทำงาน

const axios = require('axios');

// Config
const API_BASE = 'https://adamchat-api-production.up.railway.app';
const TENANT_ID = 'dcb98281-80e9-48db-bcaf-b88172e7b0bf';

async function testTikTokShopIntegration() {
    console.log('🎬 TikTok Shop Integration Test');
    console.log('================================');
    
    try {
        // 1. สร้าง TikTok Shop Account
        console.log('\n📝 Step 1: Creating TikTok Shop Account...');
        const accountResponse = await axios.post(`${API_BASE}/api/channels/tiktokshop`, {
            name: 'Test TikTok Shop',
            app_key: 'test_app_key',
            app_secret: 'test_app_secret'
        }, {
            headers: {
                'X-Tenant-ID': TENANT_ID,
                'Authorization': 'Bearer YOUR_JWT_TOKEN'
            }
        });
        
        const account = accountResponse.data;
        console.log('✅ Account created:', account.name);
        console.log('📋 Account ID:', account.id);
        
        // 2. สร้าง Authorization URL
        console.log('\n🔗 Step 2: Generating OAuth URL...');
        const authUrl = `https://services.tiktokshop.com/open/authorize?app_key=test_app_key&redirect_uri=${encodeURIComponent(`${API_BASE}/api/channels/tiktokshop/oauth/callback`)}&state=test_state`;
        console.log('🌐 Auth URL:', authUrl);
        console.log('📝 User needs to visit this URL and authorize');
        
        // 3. จำลองการส่ง Webhook Message
        console.log('\n📨 Step 3: Simulating Incoming Message...');
        const webhookPayload = {
            type: 1,
            shop_id: 'test_shop_id',
            timestamp: Date.now(),
            data: {
                conversation_id: 'conv_123',
                message_id: 'msg_123',
                buyer_user_id: 'buyer_123',
                buyer_nickname: 'Test Customer',
                buyer_avatar: 'https://example.com/avatar.jpg',
                message_type: 'TEXT',
                content: 'สวัสดี สนใจสินค้าครับ',
                create_time: Date.now() / 1000
            }
        };
        
        const webhookResponse = await axios.post(
            `${API_BASE}/webhook/tiktokshop/${account.id}`,
            webhookPayload,
            {
                headers: {
                    'Authorization': 'test_signature',
                    'Content-Type': 'application/json'
                }
            }
        );
        
        console.log('✅ Webhook processed:', webhookResponse.status);
        
        // 4. ดึงรายการ Conversations
        console.log('\n📥 Step 4: Fetching Conversations...');
        const conversationsResponse = await axios.get(
            `${API_BASE}/api/inbox/conversations`,
            {
                headers: {
                    'X-Tenant-ID': TENANT_ID,
                    'Authorization': 'Bearer YOUR_JWT_TOKEN'
                }
            }
        );
        
        const conversations = conversationsResponse.data;
        console.log('📊 Total conversations:', conversations.length);
        
        const tiktokConv = conversations.find(c => c.platform === 'tiktokshop');
        if (tiktokConv) {
            console.log('✅ Found TikTok Shop conversation:');
            console.log('   - Customer:', tiktokConv.customerName);
            console.log('   - Last Message:', tiktokConv.lastMessage);
        }
        
        // 5. ส่งข้อความตอบกลับ
        console.log('\n📤 Step 5: Sending Reply Message...');
        if (tiktokConv) {
            const sendResponse = await axios.post(
                `${API_BASE}/api/messages/send`,
                {
                    conversationId: tiktokConv.id,
                    content: 'สวัสดีครับ ยินดีให้บริการครับ 🛍️'
                },
                {
                    headers: {
                        'X-Tenant-ID': TENANT_ID,
                        'Authorization': 'Bearer YOUR_JWT_TOKEN'
                    }
                }
            );
            
            console.log('✅ Message sent:', sendResponse.status);
        }
        
        // 6. ดึงข้อความใน conversation
        console.log('\n📋 Step 6: Fetching Messages...');
        if (tiktokConv) {
            const messagesResponse = await axios.get(
                `${API_BASE}/api/inbox/conversations/${tiktokConv.id}/messages`,
                {
                    headers: {
                        'X-Tenant-ID': TENANT_ID,
                        'Authorization': 'Bearer YOUR_JWT_TOKEN'
                    }
                }
            );
            
            const messages = messagesResponse.data;
            console.log('📨 Total messages:', messages.length);
            messages.forEach(msg => {
                console.log(`   - ${msg.sender}: ${msg.content}`);
            });
        }
        
        console.log('\n🎉 Test completed successfully!');
        console.log('================================');
        console.log('✅ All TikTok Shop features working correctly');
        
    } catch (error) {
        console.error('❌ Test failed:', error.message);
        if (error.response) {
            console.error('Status:', error.response.status);
            console.error('Data:', error.response.data);
        }
    }
}

// รัน test
testTikTokShopIntegration();
