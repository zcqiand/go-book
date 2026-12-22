	m.HandleFunc(http.MethodGet+" "+options.BaseURL+"/api/catalog/models", wrapper.CatalogListModels)
	m.HandleFunc(http.MethodPost+" "+options.BaseURL+"/api/catalog/models", wrapper.CatalogCreateModel)
	m.HandleFunc(http.MethodDelete+" "+options.BaseURL+"/api/catalog/models/{code}", wrapper.CatalogDeleteModel)
	m.HandleFunc(http.MethodPut+" "+options.BaseURL+"/api/catalog/models/{code}", wrapper.CatalogUpdateModel)