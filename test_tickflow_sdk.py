import sys
import os

sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'tickflow'))

from tickflow import TickFlow

def test_free_tickflow():
    print("\n" + "="*60)
    print("测试免费 TickFlow 服务 (原接口)")
    print("="*60)
    
    try:
        tf = TickFlow.free()
        
        print("\n1. 获取交易所列表...")
        exchanges = tf.exchanges.list()
        print(f"   成功获取 {len(exchanges)} 个交易所")
        for ex in exchanges[:3]:
            print(f"   - {ex['id']}: {ex['name']}")
        
        print("\n2. 获取标的信息...")
        instruments = tf.instruments.get(symbols=["600000.SH"])
        print(f"   成功获取 {len(instruments)} 个标的")
        for ins in instruments:
            print(f"   - {ins['symbol']}: {ins['name']}")
        
        print("\n✅ 免费服务测试通过")
        return True
        
    except Exception as e:
        print(f"❌ 免费服务测试失败: {e}")
        import traceback
        traceback.print_exc()
        return False

def test_local_tickflow():
    print("\n" + "="*60)
    print("测试本地 TDX API 服务器")
    print("="*60)
    
    try:
        tf = TickFlow(
            api_key="demo-key",
            base_url="http://localhost:8080"
        )
        
        print("\n1. 获取交易所列表...")
        exchanges = tf.exchanges.list()
        print(f"   成功获取 {len(exchanges)} 个交易所")
        for ex in exchanges:
            print(f"   - {ex['id']}: {ex['name']}")
        
        print("\n2. 获取标的池列表...")
        universes = tf.universes.list()
        print(f"   成功获取 {len(universes)} 个标的池")
        for uni in universes:
            print(f"   - {uni['id']}: {uni['name']}")
        
        print("\n3. 获取标的信息...")
        instruments = tf.instruments.get(symbol=["600000.SH", "000001.SZ"])
        print(f"   成功获取 {len(instruments)} 个标的")
        for ins in instruments:
            print(f"   - {ins['symbol']}: {ins['name']}")
        
        print("\n4. 获取实时行情...")
        quotes = tf.quotes.get(symbols=["600000.SH", "000001.SZ"])
        print(f"   成功获取 {len(quotes)} 个行情")
        for q in quotes:
            print(f"   - {q['symbol']}: 现价={q['last_price']}, 昨收={q['prev_close']}")
        
        print("\n5. 获取 K 线数据...")
        klines = tf.klines.get("600000.SH", period="1d", count=20)
        print(f"   成功获取 {len(klines['timestamp'])} 根 K 线")
        if len(klines['timestamp']) > 0:
            print(f"   最新 K 线: 时间={klines['timestamp'][-1]}, 收盘={klines['close'][-1]}")
        
        print("\n6. 获取日内分钟 K 线...")
        intraday = tf.klines.intraday("600000.SH", period="1m")
        print(f"   成功获取 {len(intraday['timestamp'])} 根分钟 K 线")
        
        print("\n✅ 本地 TDX API 服务测试通过")
        return True
        
    except Exception as e:
        print(f"❌ 本地 TDX API 服务测试失败: {e}")
        import traceback
        traceback.print_exc()
        return False

def main():
    print("开始测试 TickFlow SDK 兼容性...")
    
    results = []
    
    results.append(("本地 TDX API", test_local_tickflow()))
    
    print("\n" + "="*60)
    print("测试结果汇总")
    print("="*60)
    for name, result in results:
        status = "✅ 通过" if result else "❌ 失败"
        print(f"{name}: {status}")
    
    all_passed = all(r[1] for r in results)
    print("\n" + "="*60)
    if all_passed:
        print("🎉 恭喜！所有测试通过！")
        print("\n使用方式:")
        print("  # 使用免费服务 (原接口)")
        print("  tf = TickFlow.free()")
        print("\n  # 使用本地 TDX API 服务器")
        print("  tf = TickFlow(api_key='demo-key', base_url='http://localhost:8080')")
    else:
        print("⚠️  部分测试失败")
    print("="*60)

if __name__ == "__main__":
    main()
