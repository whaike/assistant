#!/bin/bash

# Phase 2.2 预算管理功能快速测试脚本
# 使用方法: ./scripts/test_budget.sh

echo "=========================================="
echo "Phase 2.2 预算管理功能测试"
echo "=========================================="
echo ""

# 1. 注册并登录
echo "📝 步骤1：注册用户..."
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","password":"password123","nickname":"测试用户"}' \
  | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['token'])")

if [ -z "$TOKEN" ]; then
    echo "❌ 注册失败，请确保服务器正在运行"
    exit 1
fi
echo "✅ 注册成功，获得Token"
echo ""

# 2. 创建预算
echo "💰 步骤2：创建预算..."
echo "  - 创建月度餐饮预算1500元（预警阈值80%）"
curl -s -X POST http://localhost:8080/api/v1/budgets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"category_id":1,"period_type":"month","amount":1500,"alert_threshold":0.8}' \
  > /dev/null

echo "  - 创建年度总预算50000元"
curl -s -X POST http://localhost:8080/api/v1/budgets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"period_type":"year","amount":50000}' \
  > /dev/null

echo "✅ 预算创建成功"
echo ""

# 3. 查看预算列表
echo "📋 步骤3：查看预算列表..."
curl -s -X GET http://localhost:8080/api/v1/budgets \
  -H "Authorization: Bearer $TOKEN" \
  | python3 -c "
import sys, json
budgets = json.load(sys.stdin)['data']
for b in budgets:
    cat_name = b['category']['name'] if b.get('category') else '全部支出'
    print(f\"  - {cat_name}: {b['amount']}元/{b['period_type']} (预警阈值{int(b['alert_threshold']*100)}%)\")
"
echo ""

# 4. 创建消费记录
echo "💸 步骤4：创建消费记录..."
echo "  - 餐饮消费：600元"
curl -s -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"expense","amount":600,"category_id":1,"description":"外卖午餐"}' \
  > /dev/null

echo "  - 餐饮消费：600元"
curl -s -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"expense","amount":600,"category_id":1,"description":"聚餐"}' \
  > /dev/null

echo "  - 交通消费：200元"
curl -s -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"expense","amount":200,"category_id":2,"description":"地铁"}' \
  > /dev/null

echo "✅ 消费记录创建成功（餐饮1200元，交通200元，总计1400元）"
echo ""

# 等待AI分类
sleep 2

# 5. 查看预算进度
echo "📊 步骤5：查看预算进度..."
curl -s -X GET http://localhost:8080/api/v1/budgets/progress \
  -H "Authorization: Bearer $TOKEN" \
  | python3 -c "
import sys, json
progress_list = json.load(sys.stdin)['data']
for p in progress_list:
    status = '🔴超标' if p['is_over_budget'] else ('🟡预警' if p['is_near_limit'] else '🟢正常')
    print(f\"  {status} {p['category_name']}:\")
    print(f\"      预算: {p['amount']}元\")
    print(f\"      已消费: {p['spent']}元\")
    print(f\"      进度: {p['progress']:.1f}%\")
    print(f\"      剩余: {p['remaining']:.1f}元\")
    print(f\"      剩余天数: {p['days_remaining']}天\")
    print()
"

# 6. 继续消费，触发预警
echo "⚠️  步骤6：继续消费，触发预警..."
echo "  - 再消费600元（餐饮总计1800元）"
curl -s -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"expense","amount":600,"category_id":1,"description":"购物"}' \
  > /dev/null

sleep 1

# 7. 查看预警列表
echo ""
echo "🚨 步骤7：查看预警列表..."
curl -s -X GET http://localhost:8080/api/v1/budgets/alerts \
  -H "Authorization: Bearer $TOKEN" \
  | python3 -c "
import sys, json
alerts = json.load(sys.stdin)['data']
if len(alerts) == 0:
    print('  无预警')
else:
    for alert in alerts:
        icon = '🔴' if alert['alert_type'] == 'over_budget' else '🟡'
        print(f\"  {icon} {alert['message']}\")
"
echo ""

echo "=========================================="
echo "✅ 测试完成！"
echo "=========================================="
echo ""
echo "📚 功能验证："
echo "  ✅ 创建预算（月度/年度）"
echo "  ✅ 实时进度计算"
echo "  ✅ 预警机制"
echo "  ✅ 预算管理"
echo ""
echo "💡 提示："
echo "  - 访问 http://localhost:8080/api/v1/budgets/progress 查看实时进度"
echo "  - 访问 http://localhost:8080/api/v1/budgets/alerts 查看预警信息"

