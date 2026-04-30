'use client'

import { useState } from 'react'
import api from '@/lib/api'

export default function RechargePage() {
  const [amount, setAmount] = useState('')
  const [payMethod, setPayMethod] = useState('usdt')
  const [loading, setLoading] = useState(false)
  const [orderInfo, setOrderInfo] = useState<any>(null)
  const [error, setError] = useState('')

  const handleCreateOrder = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      const res = await api.post('/recharge/create', {
        amount: parseFloat(amount),
        pay_method: payMethod,
        purpose: 'entry_fee',
      })

      if (res.data.code === 0) {
        setOrderInfo(res.data.data)
      } else {
        setError(res.data.message || '创建订单失败')
      }
    } catch (err: any) {
      setError(err.response?.data?.message || '网络错误')
    } finally {
      setLoading(false)
    }
  }

  return (
    <main className="min-h-screen p-8">
      <div className="max-w-md mx-auto">
        <h1 className="text-3xl font-bold mb-6">充值</h1>

        {error && (
          <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
            {error}
          </div>
        )}

        {!orderInfo ? (
          <form onSubmit={handleCreateOrder} className="bg-white rounded-lg shadow p-6">
            <div className="mb-4">
              <label className="block text-gray-700 mb-2">充值金额</label>
              <input
                type="number"
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                className="w-full px-4 py-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="请输入充值金额"
                required
              />
            </div>

            <div className="mb-6">
              <label className="block text-gray-700 mb-2">支付方式</label>
              <select
                value={payMethod}
                onChange={(e) => setPayMethod(e.target.value)}
                className="w-full px-4 py-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              >
                <option value="usdt">USDT</option>
                <option value="alipay">支付宝</option>
                <option value="wechat">微信</option>
                <option value="paypal">PayPal（暂未开放）</option>
                <option value="credit_card">信用卡（暂未开放）</option>
              </select>
            </div>

            <button
              type="submit"
              disabled={loading}
              className="w-full bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700 disabled:opacity-50"
            >
              {loading ? '创建中...' : '创建订单'}
            </button>
          </form>
        ) : (
          <div className="bg-white rounded-lg shadow p-6">
            <h2 className="text-xl font-semibold mb-4">订单信息</h2>
            <div className="space-y-2">
              <p><span className="text-gray-600">订单号：</span>{orderInfo.order_no}</p>
              <p><span className="text-gray-600">金额：</span>¥{orderInfo.amount}</p>
              <p><span className="text-gray-600">支付方式：</span>{orderInfo.pay_method}</p>
              <p><span className="text-gray-600">状态：</span>{orderInfo.status}</p>
              <p><span className="text-gray-600">支付链接：</span></p>
              <a href={orderInfo.pay_url} target="_blank" rel="noopener noreferrer" className="text-blue-600 hover:underline break-all">
                {orderInfo.pay_url}
              </a>
            </div>
            <button
              onClick={() => setOrderInfo(null)}
              className="mt-4 w-full bg-gray-600 text-white py-3 rounded-lg hover:bg-gray-700"
            >
              返回
            </button>
          </div>
        )}
      </div>
    </main>
  )
}
