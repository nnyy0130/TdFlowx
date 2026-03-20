import sys
import os

sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'tickflow'))

import httpx
import json

BASE_URL = "http://localhost:8080"
API_KEY = "demo-key"

def test_health():
    print("\n=== 测试健康检查 ===")
    try:
        response = httpx.get(f"{BASE_URL}/v1/health")
        print(f"状态码: {response.status_code}")
        print(f"响应: {response.json()}")
        return response.status_code == 200
    except Exception as e:
        print(f"错误: {e}")
        return False

def test_exchanges():
    print("\n=== 测试交易所接口 ===")
    try:
        headers = {"x-api-key": API_KEY}
        response = httpx.get(f"{BASE_URL}/v1/exchanges", headers=headers)
        print(f"状态码: {response.status_code}")
        print(f"响应: {json.dumps(response.json(), ensure_ascii=False, indent=2)}")
        return response.status_code == 200
    except Exception as e:
        print(f"错误: {e}")
        return False

def test_universes():
    print("\n=== 测试标的池接口 ===")
    try:
        headers = {"x-api-key": API_KEY}
        response = httpx.get(f"{BASE_URL}/v1/universes", headers=headers)
        print(f"状态码: {response.status_code}")
        print(f"响应: {json.dumps(response.json(), ensure_ascii=False, indent=2)}")
        return response.status_code == 200
    except Exception as e:
        print(f"错误: {e}")
        return False

def test_quotes():
    print("\n=== 测试实时行情接口 ===")
    try:
        headers = {"x-api-key": API_KEY}
        params = {"symbols": "600000.SH,000001.SZ"}
        response = httpx.get(f"{BASE_URL}/v1/quotes", headers=headers, params=params)
        print(f"状态码: {response.status_code}")
        print(f"响应: {json.dumps(response.json(), ensure_ascii=False, indent=2)}")
        return response.status_code == 200
    except Exception as e:
        print(f"错误: {e}")
        return False

def test_klines():
    print("\n=== 测试 K 线接口 ===")
    try:
        headers = {"x-api-key": API_KEY}
        params = {
            "symbol": "600000.SH",
            "period": "1d",
            "count": 10
        }
        response = httpx.get(f"{BASE_URL}/v1/klines", headers=headers, params=params)
        print(f"状态码: {response.status_code}")
        result = response.json()
        if "data" in result:
            data = result["data"]
            print(f"K线数量: {len(data.get('timestamp', []))}")
        print(f"完整响应: {json.dumps(result, ensure_ascii=False, indent=2)}")
        return response.status_code == 200
    except Exception as e:
        print(f"错误: {e}")
        import traceback
        traceback.print_exc()
        return False

def test_klines_intraday():
    print("\n=== 测试日内 K 线接口 ===")
    try:
        headers = {"x-api-key": API_KEY}
        params = {
            "symbol": "600000.SH",
            "period": "1m"
        }
        response = httpx.get(f"{BASE_URL}/v1/klines/intraday", headers=headers, params=params)
        print(f"状态码: {response.status_code}")
        result = response.json()
        if "data" in result:
            data = result["data"]
            print(f"分钟K线数量: {len(data.get('timestamp', []))}")
        print(f"完整响应: {json.dumps(result, ensure_ascii=False, indent=2)}")
        return response.status_code == 200
    except Exception as e:
        print(f"错误: {e}")
        import traceback
        traceback.print_exc()
        return False

def test_instruments():
    print("\n=== 测试标的信息接口 ===")
    try:
        headers = {"x-api-key": API_KEY}
        params = {"symbols": "600000.SH,000001.SZ"}
        response = httpx.get(f"{BASE_URL}/v1/instruments", headers=headers, params=params)
        print(f"状态码: {response.status_code}")
        print(f"响应: {json.dumps(response.json(), ensure_ascii=False, indent=2)}")
        return response.status_code == 200
    except Exception as e:
        print(f"错误: {e}")
        return False

def main():
    print("开始测试 TDX API 服务器...")
    print(f"服务器地址: {BASE_URL}")
    
    results = []
    results.append(("健康检查", test_health()))
    results.append(("交易所", test_exchanges()))
    results.append(("标的池", test_universes()))
    results.append(("实时行情", test_quotes()))
    results.append(("K线数据", test_klines()))
    results.append(("日内K线", test_klines_intraday()))
    results.append(("标的信息", test_instruments()))
    
    print("\n" + "="*50)
    print("测试结果汇总:")
    print("="*50)
    for name, result in results:
        status = "✅ 通过" if result else "❌ 失败"
        print(f"{name}: {status}")
    
    all_passed = all(r[1] for r in results)
    print("\n" + "="*50)
    if all_passed:
        print("🎉 所有测试通过！")
    else:
        print("⚠️  部分测试失败")
    print("="*50)

if __name__ == "__main__":
    main()
