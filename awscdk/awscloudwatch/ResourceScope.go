package awscloudwatch


// Limits scoped actions to resources of one type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var scopedResourceType ScopedResourceType
//   var signalType SignalType
//
//   resourceScope := &ResourceScope{
//   	ResourceType: scopedResourceType,
//
//   	// the properties below are optional
//   	DataScope: &DataScope{
//   		RowScopeGroups: &[]RowScopeGroup{
//   			&RowScopeGroup{
//   				Conditions: &[]RowScope{
//   					&RowScope{
//   						Field: jsii.String("field"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   		SignalTypes: &[]SignalType{
//   			signalType,
//   		},
//   	},
//   	ResourceArns: &[]*string{
//   		jsii.String("resourceArns"),
//   	},
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   }
//
type ResourceScope struct {
	// The resource type.
	ResourceType ScopedResourceType `field:"required" json:"resourceType" yaml:"resourceType"`
	// The signal types and row conditions that filter which log and trace rows the principal reads.
	//
	// Only on `ScopedResourceType.DATASET`. The filter applies at read time and is not a containment
	// boundary: it does not filter metrics, dataset creation and export, AI-assisted summaries or
	// prompt playground runs.
	// Default: - rows are not limited.
	//
	DataScope *DataScope `field:"optional" json:"dataScope" yaml:"dataScope"`
	// Up to 5 resource ARNs.
	// Default: - every resource of the type.
	//
	ResourceArns *[]*string `field:"optional" json:"resourceArns" yaml:"resourceArns"`
	// Up to 3 tags that a resource must carry.
	// Default: - no tag condition.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

