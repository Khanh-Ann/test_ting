"use client";

import React, { useEffect, useRef, useState } from "react";
import "./Page.css";

interface Kol {
  kolID: number;
  language: string;
  education: string;
  expectedSalary: number;
  portraitURL: string;
}

const Page = () => {
  const [kols, setKols] = useState<Kol[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    fetch("http://localhost:8080/kols")
      .then((res) => {
        if (!res.ok) throw new Error("Không thể lấy dữ liệu KOL");
        return res.json();
      })
      .then((data) => {
        console.log("Dữ liệu từ backend:", data);
        setKols(data.kol || []);
        setLoading(false);
      })
      .catch((err) => {
        setError(err.message);
        setLoading(false);
      });
  }, []);

  const scrollLeft = () => {
    scrollRef.current?.scrollBy({ left: -300, behavior: "smooth" });
  };

  const scrollRight = () => {
    scrollRef.current?.scrollBy({ left: 300, behavior: "smooth" });
  };

  if (loading) return <p className="loading">Đang tải KOLs...</p>;
  if (error) return <p className="error">Lỗi: {error}</p>;

  return (
    <div>
      <h1 className="header">DANH SÁCH KOLs</h1>

      <div className="kol-list-wrapper">
        <button className="scroll-button" onClick={scrollLeft}>◀</button>

        <div className="kol-list" ref={scrollRef}>
          {kols.map((kol) => (
            <div className="kol-card" key={kol.kolID}>
              <img src={kol.portraitURL} alt={`KOL ${kol.kolID}`} />
              <p><strong>Language:</strong> {kol.language}</p>
              <p><strong>Education:</strong> {kol.education}</p>
              <p><strong>Salary:</strong> ${kol.expectedSalary}</p>
            </div>
          ))}
        </div>

        <button className="scroll-button" onClick={scrollRight}>▶</button>
      </div>
    </div>
  );
};

export default Page;
