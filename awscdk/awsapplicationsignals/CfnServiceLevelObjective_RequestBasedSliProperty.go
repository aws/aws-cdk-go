package awsapplicationsignals


// This structure contains information about the performance metric that a request-based SLO monitors.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   requestBasedSliProperty := &RequestBasedSliProperty{
//   	RequestBasedSliMetric: &RequestBasedSliMetricProperty{
//   		CompositeSliConfig: &CompositeSliConfigProperty{
//   			SelectionConfig: &SelectionConfigProperty{
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				Pattern: jsii.String("pattern"),
//   			},
//
//   			// the properties below are optional
//   			CompositeSliComponents: &[]interface{}{
//   				&CompositeSliComponentProperty{
//   					OperationName: jsii.String("operationName"),
//   				},
//   			},
//   		},
//   		DependencyConfig: &DependencyConfigProperty{
//   			DependencyKeyAttributes: map[string]*string{
//   				"dependencyKeyAttributesKey": jsii.String("dependencyKeyAttributes"),
//   			},
//   			DependencyOperationName: jsii.String("dependencyOperationName"),
//   		},
//   		KeyAttributes: map[string]*string{
//   			"keyAttributesKey": jsii.String("keyAttributes"),
//   		},
//   		MetricName: jsii.String("metricName"),
//   		MetricSource: &MetricSourceProperty{
//   			MetricSourceKeyAttributes: map[string]*string{
//   				"metricSourceKeyAttributesKey": jsii.String("metricSourceKeyAttributes"),
//   			},
//
//   			// the properties below are optional
//   			MetricSourceAttributes: map[string]*string{
//   				"metricSourceAttributesKey": jsii.String("metricSourceAttributes"),
//   			},
//   		},
//   		MetricType: jsii.String("metricType"),
//   		MonitoredRequestCountMetric: &MonitoredRequestCountMetricProperty{
//   			BadCountMetric: &[]interface{}{
//   				&MetricDataQueryProperty{
//   					Id: jsii.String("id"),
//
//   					// the properties below are optional
//   					AccountId: jsii.String("accountId"),
//   					Expression: jsii.String("expression"),
//   					MetricStat: &MetricStatProperty{
//   						Metric: &MetricProperty{
//   							Dimensions: &[]interface{}{
//   								&DimensionProperty{
//   									Name: jsii.String("name"),
//   									Value: jsii.String("value"),
//   								},
//   							},
//   							MetricName: jsii.String("metricName"),
//   							Namespace: jsii.String("namespace"),
//   						},
//   						Period: jsii.Number(123),
//   						Stat: jsii.String("stat"),
//
//   						// the properties below are optional
//   						Unit: jsii.String("unit"),
//   					},
//   					ReturnData: jsii.Boolean(false),
//   				},
//   			},
//   			GoodCountMetric: &[]interface{}{
//   				&MetricDataQueryProperty{
//   					Id: jsii.String("id"),
//
//   					// the properties below are optional
//   					AccountId: jsii.String("accountId"),
//   					Expression: jsii.String("expression"),
//   					MetricStat: &MetricStatProperty{
//   						Metric: &MetricProperty{
//   							Dimensions: &[]interface{}{
//   								&DimensionProperty{
//   									Name: jsii.String("name"),
//   									Value: jsii.String("value"),
//   								},
//   							},
//   							MetricName: jsii.String("metricName"),
//   							Namespace: jsii.String("namespace"),
//   						},
//   						Period: jsii.Number(123),
//   						Stat: jsii.String("stat"),
//
//   						// the properties below are optional
//   						Unit: jsii.String("unit"),
//   					},
//   					ReturnData: jsii.Boolean(false),
//   				},
//   			},
//   		},
//   		OperationName: jsii.String("operationName"),
//   		TotalRequestCountMetric: &[]interface{}{
//   			&MetricDataQueryProperty{
//   				Id: jsii.String("id"),
//
//   				// the properties below are optional
//   				AccountId: jsii.String("accountId"),
//   				Expression: jsii.String("expression"),
//   				MetricStat: &MetricStatProperty{
//   					Metric: &MetricProperty{
//   						Dimensions: &[]interface{}{
//   							&DimensionProperty{
//   								Name: jsii.String("name"),
//   								Value: jsii.String("value"),
//   							},
//   						},
//   						MetricName: jsii.String("metricName"),
//   						Namespace: jsii.String("namespace"),
//   					},
//   					Period: jsii.Number(123),
//   					Stat: jsii.String("stat"),
//
//   					// the properties below are optional
//   					Unit: jsii.String("unit"),
//   				},
//   				ReturnData: jsii.Boolean(false),
//   			},
//   		},
//   	},
//
//   	// the properties below are optional
//   	ComparisonOperator: jsii.String("comparisonOperator"),
//   	MetricThreshold: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-applicationsignals-servicelevelobjective-requestbasedsli.html
//
type CfnServiceLevelObjective_RequestBasedSliProperty struct {
	// A structure that contains information about the metric that the SLO monitors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-applicationsignals-servicelevelobjective-requestbasedsli.html#cfn-applicationsignals-servicelevelobjective-requestbasedsli-requestbasedslimetric
	//
	RequestBasedSliMetric interface{} `field:"required" json:"requestBasedSliMetric" yaml:"requestBasedSliMetric"`
	// The arithmetic operation used when comparing the specified metric to the threshold.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-applicationsignals-servicelevelobjective-requestbasedsli.html#cfn-applicationsignals-servicelevelobjective-requestbasedsli-comparisonoperator
	//
	ComparisonOperator *string `field:"optional" json:"comparisonOperator" yaml:"comparisonOperator"`
	// This value is the threshold that the observed metric values of the SLI metric are compared to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-applicationsignals-servicelevelobjective-requestbasedsli.html#cfn-applicationsignals-servicelevelobjective-requestbasedsli-metricthreshold
	//
	MetricThreshold *float64 `field:"optional" json:"metricThreshold" yaml:"metricThreshold"`
}

