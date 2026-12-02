module Main (main) where

import Data.Char (isSpace)
import Data.List (elemIndex, sortOn)
import System.Environment (getArgs)

main :: IO ()
main = do
    input <- readFile "input.txt"
    case traverse colIdx (filter (not . isSpace) input) of
        Left err -> putStrLn err
        Right items -> do
            putStrLn ("p1 answer: " ++ show (getDistance items))
            putStrLn ("p2 answer: " ++ show (getDistance $ rearrange items))

colours :: String
colours = "roygbv"

rearrange :: [Int] -> [Int]
rearrange = sortOn (\p -> negate p `mod` 6)

colIdx :: Char -> Either String Int
colIdx char = maybe (Left ("invalid colour " ++ show char)) Right $ elemIndex char colours

step :: Int -> Int -> Int
step i c = (c - i - 1) `mod` 6 + 1

getDistance :: [Int] -> Int
getDistance items = sum (zipWith step (0 : items) items)
