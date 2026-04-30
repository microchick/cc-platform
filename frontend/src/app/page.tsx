'use client'

import { useState, useEffect } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import { useAuthStore } from '@/lib/store'
import api from '@/lib/api'

export default function Home() {
  const router = useRouter()
  const { token, user, logout } = useAuthStore()
  const [profile, setProfile] = useState<any>(null)

  useEffect(() => {
    if (token) {
      fetchProfile()
    }
  }, [token])

  const fetchProfile = async () => {
    try {
      const res = await api.get('/user/profile')
      setProfile(res.data)
    } catch (err) {
      console.error('获取个人信息失败', err)
    }
  }

  const handleLogout = () => {
    logout()
    router.push('/login')
  }

  if (!token) {
    return (
      <main className="min-h-screen flex flex-col items-center justify-center p-8">
        <h1 className="text-4xl font-bold mb-8">CC分销平台</h1>
        <div className="flex gap-4">
          <Link href="/login" className="px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700">
            登录
          </Link>
          <Link href="/register" className="px-6 py-3 bg-green-600 text-white rounded-lg hover:bg-green-700">
            注册
          </Link>
        </div>
      </main>
    )
  }

  return (
    <main className="min-h-screen p-8">
      <div className="max-w-4xl mx-auto">
        <div className="flex justify-between items-center mb-8">
          <h1 className="text-3xl font-bold">CC分销平台</h1>
          <button onClick={handleLogout} className="px-4 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700">
            退出登录
          </button>
        </div>

        {profile && (
          <div className="bg-white rounded-lg shadow p-6 mb-6">
            <h2 className="text-xl font-semibold mb-4">个人信息</h2>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <p className="text-gray-600">用户名</p>
                <p className="font-medium">{profile.username}</p>
              </div>
              <div>
                <p className="text-gray-600">角色</p>
                <p className="font-medium">{profile.role === 'volunteer' ? '志愿者' : '众筹者'}</p>
              </div>
              <div>
                <p className="text-gray-600">等级</p>
                <p className="font-medium">L{profile.level}</p>
              </div>
              <div>
                <p className="text-gray-600">余额</p>
                <p className="font-medium">¥{profile.balance}</p>
              </div>
              <div>
                <p className="text-gray-600">押金总额</p>
                <p className="font-medium">¥{profile.deposit_total}</p>
              </div>
              <div>
                <p className="text-gray-600">待提现收益</p>
                <p className="font-medium">¥{profile.pending_benefit_total}</p>
              </div>
            </div>
          </div>
        )}

        <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
          <Link href="/recharge" className="bg-white rounded-lg shadow p-6 text-center hover:shadow-lg">
            <p className="text-2xl mb-2">💰</p>
            <p className="font-medium">充值</p>
          </Link>
          <Link href="/withdraw" className="bg-white rounded-lg shadow p-6 text-center hover:shadow-lg">
            <p className="text-2xl mb-2">💸</p>
            <p className="font-medium">提现</p>
          </Link>
          <Link href="/team" className="bg-white rounded-lg shadow p-6 text-center hover:shadow-lg">
            <p className="text-2xl mb-2">👥</p>
            <p className="font-medium">团队</p>
          </Link>
          <Link href="/position" className="bg-white rounded-lg shadow p-6 text-center hover:shadow-lg">
            <p className="text-2xl mb-2">📊</p>
            <p className="font-medium">我的位置</p>
          </Link>
          <Link href="/transactions" className="bg-white rounded-lg shadow p-6 text-center hover:shadow-lg">
            <p className="text-2xl mb-2">📝</p>
            <p className="font-medium">资金流水</p>
          </Link>
          <Link href="/deposit-task" className="bg-white rounded-lg shadow p-6 text-center hover:shadow-lg">
            <p className="text-2xl mb-2">🎯</p>
            <p className="font-medium">押金任务</p>
          </Link>
        </div>
      </div>
    </main>
  )
}
