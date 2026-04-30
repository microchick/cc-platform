'use client'

import { useState, useEffect } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import api from '@/lib/api'

export default function AdminDashboard() {
  const router = useRouter()
  const [poolInfo, setPoolInfo] = useState<any>(null)
  const [configs, setConfigs] = useState<any[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    const token = localStorage.getItem('admin_token')
    if (!token) {
      router.push('/admin/login')
      return
    }
    fetchDashboardData()
  }, [])

  const fetchDashboardData = async () => {
    setLoading(true)
    try {
      const [poolRes, configRes] = await Promise.all([
        api.get('/admin/commission-pool'),
        api.get('/admin/configs'),
      ])

      if (poolRes.data.code === 0) {
        setPoolInfo(poolRes.data.data)
      }
      if (configRes.data.code === 0) {
        setConfigs(configRes.data.data.items || [])
      }
    } catch (err) {
      console.error('获取数据失败', err)
    } finally {
      setLoading(false)
    }
  }

  const handleLogout = () => {
    localStorage.removeItem('admin_token')
    router.push('/admin/login')
  }

  return (
    <main className="min-h-screen bg-gray-100">
      <header className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 py-4 flex justify-between items-center">
          <h1 className="text-2xl font-bold">CC分销平台 - 后台管理</h1>
          <button onClick={handleLogout} className="px-4 py-2 bg-red-600 text-white rounded hover:bg-red-700">
            退出登录
          </button>
        </div>
      </header>

      <div className="max-w-7xl mx-auto px-4 py-8">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <Link href="/admin/users" className="bg-white rounded-lg shadow p-6 hover:shadow-lg">
            <p className="text-2xl mb-2">👥</p>
            <p className="font-medium">用户管理</p>
          </Link>
          <Link href="/admin/recharge" className="bg-white rounded-lg shadow p-6 hover:shadow-lg">
            <p className="text-2xl mb-2">💰</p>
            <p className="font-medium">充值订单</p>
          </Link>
          <Link href="/admin/withdraw" className="bg-white rounded-lg shadow p-6 hover:shadow-lg">
            <p className="text-2xl mb-2">💸</p>
            <p className="font-medium">提现审核</p>
          </Link>
          <Link href="/admin/commission-pool" className="bg-white rounded-lg shadow p-6 hover:shadow-lg">
            <p className="text-2xl mb-2">🏦</p>
            <p className="font-medium">佣金资金池</p>
          </Link>
          <Link href="/admin/risk" className="bg-white rounded-lg shadow p-6 hover:shadow-lg">
            <p className="text-2xl mb-2">🛡️</p>
            <p className="font-medium">风控审核</p>
          </Link>
          <Link href="/admin/configs" className="bg-white rounded-lg shadow p-6 hover:shadow-lg">
            <p className="text-2xl mb-2">⚙️</p>
            <p className="font-medium">系统配置</p>
          </Link>
          <Link href="/admin/inheritance" className="bg-white rounded-lg shadow p-6 hover:shadow-lg">
            <p className="text-2xl mb-2">🔄</p>
            <p className="font-medium">继承队列</p>
          </Link>
          <Link href="/admin/commissions" className="bg-white rounded-lg shadow p-6 hover:shadow-lg">
            <p className="text-2xl mb-2">🎁</p>
            <p className="font-medium">佣金记录</p>
          </Link>
        </div>

        {poolInfo && (
          <div className="bg-white rounded-lg shadow p-6 mb-8">
            <h2 className="text-xl font-semibold mb-4">佣金资金池概览</h2>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
              <div>
                <p className="text-gray-600">当前余额</p>
                <p className="text-2xl font-bold text-blue-600">¥{poolInfo.balance}</p>
              </div>
              <div>
                <p className="text-gray-600">累计入账</p>
                <p className="text-2xl font-bold text-green-600">¥{poolInfo.total_in}</p>
              </div>
              <div>
                <p className="text-gray-600">累计出账</p>
                <p className="text-2xl font-bold text-red-600">¥{poolInfo.total_out}</p>
              </div>
              <div>
                <p className="text-gray-600">允许透支</p>
                <p className="text-2xl font-bold">{poolInfo.allow_overdraft ? '是' : '否'}</p>
              </div>
            </div>
          </div>
        )}

        {configs.length > 0 && (
          <div className="bg-white rounded-lg shadow p-6">
            <h2 className="text-xl font-semibold mb-4">系统配置</h2>
            <div className="overflow-x-auto">
              <table className="min-w-full">
                <thead>
                  <tr className="border-b">
                    <th className="text-left py-2 px-4">配置键</th>
                    <th className="text-left py-2 px-4">配置值</th>
                    <th className="text-left py-2 px-4">说明</th>
                  </tr>
                </thead>
                <tbody>
                  {configs.slice(0, 10).map((config: any) => (
                    <tr key={config.config_key} className="border-b">
                      <td className="py-2 px-4">{config.config_key}</td>
                      <td className="py-2 px-4">{config.config_value}</td>
                      <td className="py-2 px-4">{config.description}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </div>
    </main>
  )
}
