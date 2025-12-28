-- player_position.lua (module)
local M = {}
M.f = true
M.player_pos = vmath.vector3()
M.mapsize = vmath.vector4()
M.field_cleared = false
M.collection_positions = {}
M.current_collection = nil
M.coins = 0
local enemies = {}
M.n_en = 0


-- Function to save the player's position in the current collection
function M.save_position(collection_name, position)
	M.collection_positions[collection_name] = position
end

-- Function to retrieve the player's position for a collection (or a default if not visited)
function M.get_position(collection_name)
	return M.collection_positions[collection_name]  -- Default to (0, 0, 0) if no position is stored
end


function M.save_enemy(id)
	M.n_en = M.n_en +1
	if id then
		table.insert(enemies,id)
		--enemies[id] = 1
		
		print("Registered enemy:", id)
	end
	print("Current enemies number:", M.n_en)
end

function M.delete_enemy(id)
	M.n_en = M.n_en - 1
	if enemies[id] then
		enemies[id] = nil
		
		print("Unregistered soldier:", id)
	end
	print("Current soldiers:",  M.n_en)
end

function M.is_clear()
	return M.n_en == 0
end

return M
