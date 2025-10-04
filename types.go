package lrac

type (
	DatasetsResponse struct {
		Result []struct {
			Name  string `json:"name"`
			Title string `json:"title"`
		} `json:"result"`
		Success bool `json:"success"`
	}
	DatasetResponse struct {
		Result struct {
			Description     string `json:"description"`
			External        bool   `json:"external"`
			Fee             string `json:"fee"`
			FileCount       int    `json:"file_count"`
			FileSize        string `json:"file_size"`
			Format          string `json:"format"`
			LastUpdated     string `json:"last_updated"`
			LicenseId       string `json:"license_id"`
			Name            string `json:"name"`
			Private         bool   `json:"private"`
			PublicResources []struct {
				FileCount int    `json:"file_count"`
				FileName  string `json:"file_name"`
				FileSize  string `json:"file_size"`
				Format    string `json:"format"`
				Name      string `json:"name"`
				RowCount  int    `json:"row_count"`
			} `json:"public_resources"`
			Resources []struct {
				FileCount int    `json:"file_count"`
				FileName  string `json:"file_name"`
				FileSize  string `json:"file_size"`
				Format    string `json:"format"`
				Name      string `json:"name"`
				RowCount  int    `json:"row_count"`
			} `json:"resources"`
			State           string `json:"state"`
			TechSpecURL     string `json:"tech_spec_url"`
			Title           string `json:"title"`
			Type            string `json:"type"`
			UpdateFrequency string `json:"update_frequency"`
			Version         string `json:"version"`
		} `json:"result"`
		Success bool `json:"success"`
	}
	DatasetFileDownloadLink struct {
		Result struct {
			DownloadURL     string `json:"download_url"`
			Resource        string `json:"resource"`
			ValidForSeconds int    `json:"valid_for_seconds"`
		} `json:"result"`
		Success bool `json:"success"`
	}
	DatasetHistoryResponse struct {
		Success        bool   `json:"success"`
		Dataset        string `json:"dataset"`
		DatasetHistory []struct {
			FileSize     string `json:"file_size"`
			FileName     string `json:"filename"`
			LastUpdated  string `json:"last_updated"`
			UnsortedDate string `json:"unsorted_date"`
		} `json:"dataset_history"`
	}
	DatasetHistoryFileDownloadLink struct {
		Result struct {
			DownloadURL     string `json:"download_url"`
			Resource        string `json:"resource"`
			ValidForSeconds int    `json:"valid_for_seconds"`
		} `json:"result"`
		Success bool `json:"success"`
	}
)
