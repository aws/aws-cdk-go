package awscloudwatch


// Filters the log and trace rows that a principal reads, at read time.
//
// Not a containment boundary: it does not filter metrics, dataset creation and export,
// AI-assisted summaries or prompt playground runs.
//
// Example:
//   var space Space
//   var checkoutTeam IRole
//
//
//   // Viewer access, with log and trace queries filtered to rows where
//   // (service.name = checkout AND environment = prod) OR (service.name = payments)
//   cloudwatch.NewAccessGrant(this, jsii.String("CheckoutView"), &AccessGrantProps{
//   	Space: Space,
//   	Principal: cloudwatch.AccessGrantPrincipal_IamRole(checkoutTeam),
//   	Permission: cloudwatch.AccessGrantPermission_READ().WithActionScopes([]ScopedAction{
//   		&ScopedAction{
//   			Actions: &[]*string{
//   				jsii.String("cloudwatch:GetRecords"),
//   				jsii.String("cloudwatch:GetMetricData"),
//   				jsii.String("cloudwatch:ListMetrics"),
//   			},
//   			Resources: &[]ResourceScope{
//   				&ResourceScope{
//   					ResourceType: cloudwatch.ScopedResourceType_DATASET(),
//   					DataScope: &DataScope{
//   						SignalTypes: &[]SignalType{
//   							cloudwatch.SignalType_LOGS(),
//   							cloudwatch.SignalType_TRACES(),
//   						},
//   						RowScopeGroups: &[]RowScopeGroup{
//   							&RowScopeGroup{
//   								Conditions: &[]RowScope{
//   									&RowScope{
//   										Field: jsii.String("resource['attributes']['service.name']"),
//   										Values: &[]*string{
//   											jsii.String("checkout"),
//   										},
//   									},
//   									&RowScope{
//   										Field: jsii.String("resource['attributes']['deployment.environment.name']"),
//   										Values: &[]*string{
//   											jsii.String("prod"),
//   										},
//   									},
//   								},
//   							},
//   							&RowScopeGroup{
//   								Conditions: &[]RowScope{
//   									&RowScope{
//   										Field: jsii.String("resource['attributes']['service.name']"),
//   										Values: &[]*string{
//   											jsii.String("payments"),
//   										},
//   									},
//   								},
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   	}),
//   })
//
type DataScope struct {
	// 1 to 20 groups of row conditions.
	//
	// A row matches when it matches every condition of any one group.
	RowScopeGroups *[]*RowScopeGroup `field:"required" json:"rowScopeGroups" yaml:"rowScopeGroups"`
	// 1 to 3 signal types that the row conditions apply to.
	//
	// The principal reads every row of a signal type this list does not name.
	SignalTypes *[]SignalType `field:"required" json:"signalTypes" yaml:"signalTypes"`
}

