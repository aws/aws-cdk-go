package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

// Properties for a CloudWatch Omni dashboard.
//
// Example:
//   var space Space
//
//
//   cloudwatch.NewOmniDashboard(this, jsii.String("ServiceHealth"), &OmniDashboardProps{
//   	Space: Space,
//   	OmniDashboardName: jsii.String("service-health"),
//   	Description: jsii.String("Service health for OrderProcessor"),
//   	Body: cloudwatch.OmniDashboardBody_FromObject(map[string]interface{}{
//   		"panels": []interface{}{
//   			map[string]interface{}{
//   				"type": jsii.String("markdown"),
//   				"title": jsii.String("Overview"),
//   				"layout": map[string]*f64{
//   					"x": jsii.Number(0),
//   					"y": jsii.Number(0),
//   					"w": jsii.Number(60),
//   					"h": jsii.Number(120),
//   				},
//   				"config": map[string]*string{
//   					"content": jsii.String("Service health for OrderProcessor."),
//   				},
//   			},
//   			map[string]interface{}{
//   				"type": jsii.String("explore"),
//   				"title": jsii.String("Lambda errors"),
//   				"layout": map[string]*f64{
//   					"x": jsii.Number(0),
//   					"y": jsii.Number(120),
//   					"w": jsii.Number(60),
//   					"h": jsii.Number(400),
//   				},
//   				"config": map[string]interface{}{
//   					"queries": []map[string]*string{
//   						map[string]*string{
//   							"queryId": jsii.String("A"),
//   							"queryLanguage": jsii.String("promql"),
//   							"queryString": jsii.String("sum(rate(aws_lambda_errors_sum{function_name=\"OrderProcessor\"}[5m]))"),
//   						},
//   					},
//   					"visualization": jsii.String("line"),
//   				},
//   			},
//   		},
//   	}),
//   })
//
type OmniDashboardProps struct {
	// The body of the dashboard.
	//
	// Updatable in place.
	Body OmniDashboardBody `field:"required" json:"body" yaml:"body"`
	// The name of the dashboard, 1 to 256 letters, digits and the characters `_.@~()-`.
	//
	// Updatable in place.
	OmniDashboardName *string `field:"required" json:"omniDashboardName" yaml:"omniDashboardName"`
	// A description of the dashboard, 1 to 1,024 characters.
	//
	// Updatable in place. Removing it leaves the previous description on the dashboard.
	// Default: - no description.
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Tags for the dashboard.
	//
	// Updatable in place.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The space that contains the dashboard.
	//
	// Create-only. A change to it replaces the dashboard.
	Space interfacesawscloudwatch.ISpaceRef `field:"required" json:"space" yaml:"space"`
}

