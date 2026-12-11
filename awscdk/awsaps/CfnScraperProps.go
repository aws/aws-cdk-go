package awsaps

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnScraper`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnScraperProps := &CfnScraperProps{
//   	Destination: &DestinationProperty{
//   		AmpConfiguration: &AmpConfigurationProperty{
//   			WorkspaceArn: jsii.String("workspaceArn"),
//   		},
//   		CloudWatchConfiguration: &CloudWatchConfigurationProperty{
//   			DatasetArn: jsii.String("datasetArn"),
//   		},
//   	},
//   	ScrapeConfiguration: &ScrapeConfigurationProperty{
//   		ConfigurationBlob: jsii.String("configurationBlob"),
//   	},
//   	Source: &SourceProperty{
//   		EksConfiguration: &EksConfigurationProperty{
//   			ClusterArn: jsii.String("clusterArn"),
//   			SubnetIds: &[]*string{
//   				jsii.String("subnetIds"),
//   			},
//
//   			// the properties below are optional
//   			SecurityGroupIds: &[]*string{
//   				jsii.String("securityGroupIds"),
//   			},
//   		},
//   		VpcConfiguration: &VpcConfigurationProperty{
//   			SecurityGroupIds: &[]*string{
//   				jsii.String("securityGroupIds"),
//   			},
//   			SubnetIds: &[]*string{
//   				jsii.String("subnetIds"),
//   			},
//   		},
//   	},
//
//   	// the properties below are optional
//   	Alias: jsii.String("alias"),
//   	Exporters: &[]interface{}{
//   		&ExporterConfigurationProperty{
//   			OpenSearchConfiguration: &OpenSearchConfigurationProperty{
//   				DomainArn: jsii.String("domainArn"),
//   			},
//   		},
//   	},
//   	RoleConfiguration: &RoleConfigurationProperty{
//   		SourceRoleArn: jsii.String("sourceRoleArn"),
//   		TargetRoleArn: jsii.String("targetRoleArn"),
//   	},
//   	ScraperLoggingConfiguration: &ScraperLoggingConfigurationProperty{
//   		LoggingDestination: &ScraperLoggingDestinationProperty{
//   			CloudWatchLogs: &CloudWatchLogDestinationProperty{
//   				LogGroupArn: jsii.String("logGroupArn"),
//   			},
//   		},
//   		ScraperComponents: &[]interface{}{
//   			&ScraperComponentProperty{
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				Config: &ComponentConfigProperty{
//   					Options: map[string]*string{
//   						"optionsKey": jsii.String("options"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html
//
type CfnScraperProps struct {
	// The Amazon Managed Service for Prometheus workspace the scraper sends metrics to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html#cfn-aps-scraper-destination
	//
	Destination interface{} `field:"required" json:"destination" yaml:"destination"`
	// The configuration in use by the scraper.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html#cfn-aps-scraper-scrapeconfiguration
	//
	ScrapeConfiguration interface{} `field:"required" json:"scrapeConfiguration" yaml:"scrapeConfiguration"`
	// The Amazon EKS cluster from which the scraper collects metrics.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html#cfn-aps-scraper-source
	//
	Source interface{} `field:"required" json:"source" yaml:"source"`
	// An optional user-assigned scraper alias.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html#cfn-aps-scraper-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// Exporter configurations for the scraper.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html#cfn-aps-scraper-exporters
	//
	Exporters interface{} `field:"optional" json:"exporters" yaml:"exporters"`
	// The role configuration in an Amazon Managed Service for Prometheus scraper.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html#cfn-aps-scraper-roleconfiguration
	//
	RoleConfiguration interface{} `field:"optional" json:"roleConfiguration" yaml:"roleConfiguration"`
	// The definition of logging configuration in an Amazon Managed Service for Prometheus workspace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html#cfn-aps-scraper-scraperloggingconfiguration
	//
	ScraperLoggingConfiguration interface{} `field:"optional" json:"scraperLoggingConfiguration" yaml:"scraperLoggingConfiguration"`
	// (Optional) The list of tag keys and values associated with the scraper.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-aps-scraper.html#cfn-aps-scraper-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

