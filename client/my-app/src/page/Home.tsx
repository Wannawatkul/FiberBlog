import { useEffect, useState } from "react";
import "./Home.css";
import axios from "axios";
import { Link } from "react-router-dom";
function Home() {
  const [apiData, setApiData] = useState([]);
  useEffect(() => {
    const fetchData = async () => {
      const apiUrl = import.meta.env.VITE_APP_API_ROOT;
      try {
        const response = await axios.get(apiUrl);
        if (response.status === 200) {
          setApiData(response?.data?.blog_records);
        }
      } catch (error) {
        console.log(error.response);
      }
    };
    fetchData();
  }, []);
  console.log(apiData);
  return (
    <div className="absolute top-0 left-1/2 -translate-x-1/2 text-2xl font-bold">
      <h1>React Application with Go fiber Backend</h1>
      {apiData &&
        apiData.map((record, index) => (
          <Link to={`/Blog/${record.id}`} key={index}>
            <div className="bg-white rounded-xl shadow-md p-5 mb-4 hover:shadow-lg transition">
              <div className="flex">
                {/* ลำดับ */}
                <div className="w-10 font-bold text-gray-500">{index + 1}.</div>

                <div className="w-32 font-semibold text-gray-700">
                  {record.title}
                </div>

                <div className="flex-1 text-gray-600">{record.post}</div>
              </div>
            </div>
          </Link>
        ))}
    </div>
  );
}

export default Home;
