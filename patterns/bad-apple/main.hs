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

type Time     = Int
type Id       = Int
type Pos      = (Double, Double, Double)
type Light    = (Id, Pos)
type Range    = (Double, Double)
type BoundBox = (Range, Range, Range)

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
boundbox :: [Light] -> BoundBox
boundbox lights = ((minimum xs, maximum xs),
                   (minimum ys, maximum ys),
                   (minimum zs, maximum zs))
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

ars :: Range -> Double -> Double
ars (x0, x1) x = (x - x0) / (x1 - x0)

color :: BoundBox -> Time -> Light -> String
color (_, _, rz) t (i, (x, y, z)) = printf "%02x%02x%02x" v v v
  where v = round (255 * (ars rz z)) :: Integer

frame :: BoundBox -> [Light] -> Time -> String
frame bb ps t = '#' : concatMap (color bb t) ps

loop :: BoundBox -> [Light] -> Time -> IO ()
loop bb ps t = do
  putStrLn (frame bb ps t)
  hFlush stdout
  threadDelay (1000000 `div` fps)
  -- loop (t + 1)

main :: IO ()
main = do
  ps <- loadPositions
  bb <- return $ boundbox ps

  hSetBuffering stdout (BlockBuffering Nothing)
  putStrLn $ "#{\"version\": 0, \"led_count\": " ++ show ledCount ++ ", \"fps\": " ++ show fps ++ "}"
  hFlush stdout
  loop bb ps 0
