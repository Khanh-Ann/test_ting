-- CreateTable
CREATE TABLE "public"."Kol" (
    "KolID" SERIAL NOT NULL,
    "UserProfileID" INTEGER NOT NULL,
    "Language" TEXT NOT NULL,
    "Education" TEXT NOT NULL,
    "ExpectedSalary" INTEGER NOT NULL,
    "ExpectedSalaryEnable" BOOLEAN NOT NULL,
    "PortraitURL" TEXT NOT NULL,

    CONSTRAINT "Kol_pkey" PRIMARY KEY ("KolID")
);
