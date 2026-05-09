import React, { useState, useEffect } from "react";
import { useParams } from "react-router-dom";
import axios from "axios";
const Blog = () => {
  const params = useParams(); // ดึง id จาก URL
  const [apiData, setApiData] = useState(null); // เก็บข้อมูล blog เริ่มต้นเป็น null
  useEffect(() => {
    const fetchData = async () => {
      const apiUrl = import.meta.env.VITE_APP_API_ROOT + "/" + params.id; // ต่อ URL เช่น http://localhost:3000/blog/7
      try {
        const response = await axios.get(apiUrl); // เรียก GET API
        console.log("response data:", response.data);
        if (response.status === 200) {
          // ถ้าสำเร็จ
          setApiData(response?.data?.data); // เก็บข้อมูล blog ไว้ใน state
        }
      } catch (error) {
        console.log(error.response);
      }
    };
    fetchData();
  }, []);
  // [] = รันแค่ครั้งเดียวตอน component โหลด
  if (!apiData) return <div>Loading...</div>;
  // ถ้าข้อมูลยังไม่มา (null) แสดง Loading... ก่อน

  console.log(apiData);
  return (
    <div>
      <div>{apiData.title}</div>
      <div>{apiData.post}</div>
    </div>
  );
};
export default Blog;
