import Control.Concurrent (threadDelay)
import System.IO
import Text.Printf (printf)
import Text.Read (readMaybe)
import System.Environment (getEnv)
import Data.List

-- 0,8.294433,-5.670322,26.206546

ledCount, fps :: Int
ledCount = 1000
fps      = 60

type Time  = Int
type Id    = Int
type Pos   = (Double, Double, Double)
type Light = (Id, Pos)

splitOn :: Char -> String -> [String]
splitOn d s = case break (== d) s of
  (a, [])       -> [a]
  (a, _ : rest) -> a : splitOn d rest

parseLine :: String -> Light
parseLine line = (read id, (read x, read y, read z))
  where id:x:y:z:_ = splitOn ',' line

first  (x, y, z) = x
second (x, y, z) = y
third  (x, y, z) = z
boundbox :: [Light] -> String
boundbox lights = show (minimum xs, maximum xs, minimum ys, maximum ys, minimum zs, maximum zs)
  where
    poss = map snd lights
    xs = map first poss
    ys = map second poss
    zs = map third poss

loadPositions :: IO [Light]
loadPositions = do
  path <- getEnv "JELKA_POSITIONS"
  contents <- readFile path
  return $ map parseLine $ lines contents

color :: [Light] -> Time -> Id -> String
color ps t i = printf "%02x%02x%02x" v (255 - v) (0 :: Int)
  where v = (i + t) `mod` 256

frame :: [Light] -> Time -> String
frame ps t = '#' : concatMap (color ps t) [0 .. ledCount - 1]

loop :: [Light] -> Time -> IO ()
loop ps t = do
  putStrLn (frame ps t)
  hFlush stdout
  threadDelay (1000000 `div` fps)
  -- loop (t + 1)

main :: IO ()
main = do
  ps <- loadPositions
  -- putStrLn $ show $ boundbox ps

  hSetBuffering stdout (BlockBuffering Nothing)
  putStrLn $ "#{\"version\": 0, \"led_count\": " ++ show ledCount ++ ", \"fps\": " ++ show fps ++ "}"
  hFlush stdout
  loop ps 0
