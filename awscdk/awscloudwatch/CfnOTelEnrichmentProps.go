package awscloudwatch


// Properties for defining a `CfnOTelEnrichment`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnOTelEnrichmentProps := &CfnOTelEnrichmentProps{
//   	EnableTagEnrichment: jsii.Boolean(false),
//   	ExcludeFilters: &[]interface{}{
//   		&OTelEnrichmentMetricSelectorProperty{
//   			Namespace: jsii.String("namespace"),
//
//   			// the properties below are optional
//   			MetricNames: &[]*string{
//   				jsii.String("metricNames"),
//   			},
//   		},
//   	},
//   	IncludeFilters: &[]interface{}{
//   		&OTelEnrichmentMetricSelectorProperty{
//   			Namespace: jsii.String("namespace"),
//
//   			// the properties below are optional
//   			MetricNames: &[]*string{
//   				jsii.String("metricNames"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-otelenrichment.html
//
type CfnOTelEnrichmentProps struct {
	// Specifies whether enriched metrics include resource tag labels.
	//
	// If true, enriched metrics include resource ARN and resource tag labels. If false, they include resource ARN labels but no resource tag labels. If you omit this property when you create the resource, the default is true. Removing this property from the template does not change the stored value; to change it, set it to true or false.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-otelenrichment.html#cfn-cloudwatch-otelenrichment-enabletagenrichment
	//
	EnableTagEnrichment interface{} `field:"optional" json:"enableTagEnrichment" yaml:"enableTagEnrichment"`
	// Removes metrics from the include set.
	//
	// Absent or empty means nothing is removed. Evaluated after IncludeFilters, so ExcludeFilters always wins.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-otelenrichment.html#cfn-cloudwatch-otelenrichment-excludefilters
	//
	ExcludeFilters interface{} `field:"optional" json:"excludeFilters" yaml:"excludeFilters"`
	// Scopes enrichment to a subset of the account's telemetry.
	//
	// Absent or empty means all namespaces are in scope. Present means only these are. The service enforces a combined cap of 100 selectors across IncludeFilters and ExcludeFilters, and rejects more than one selector for the same namespace within a direction.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudwatch-otelenrichment.html#cfn-cloudwatch-otelenrichment-includefilters
	//
	IncludeFilters interface{} `field:"optional" json:"includeFilters" yaml:"includeFilters"`
}

